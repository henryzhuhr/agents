package mq

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"example.com/gin-layout/internal/infra"
)

const (
	defaultRabbitMQURL            = "amqp://127.0.0.1:5672/"
	defaultRabbitMQConnectTimeout = 3 * time.Second
	defaultRabbitMQCloseTimeout   = 3 * time.Second
	reconnectMultiplier           = 2
	maxReconnectDelay             = 30 * time.Second
)

type RabbitMQConfig struct {
	URL            string
	URLs           []string
	ConnectTimeout time.Duration
}

// applyDefaults 为未设置的参数补全默认值。
func (c *RabbitMQConfig) applyDefaults() {
	if c.URL == "" && len(c.URLs) == 0 {
		c.URL = defaultRabbitMQURL
	}
	if c.ConnectTimeout <= 0 {
		c.ConnectTimeout = defaultRabbitMQConnectTimeout
	}
}

// validate 校验 AMQP URL。
func (c RabbitMQConfig) validate() error {
	if c.URL != "" && len(c.URLs) > 0 {
		return fmt.Errorf("infra.rabbitmq.url and urls cannot both be set")
	}
	urls := c.URLs
	if c.URL != "" {
		urls = []string{c.URL}
	}
	for _, url := range urls {
		if _, err := amqp.ParseURI(url); err != nil {
			return fmt.Errorf("invalid infra.rabbitmq URL")
		}
	}
	return nil
}

type rabbitMQResource struct {
	conn      atomic.Pointer[amqp.Connection]
	cancel    context.CancelFunc
	done      chan struct{}
	closeOnce sync.Once
	closeErr  error
}

var _ infra.Resource[*amqp.Connection] = (*rabbitMQResource)(nil)

var configureRabbitMQLogging sync.Once

// NewRabbitMQ 建立并维护 AMQP 连接。重连后，使用方需从 Client 重新获取连接并重建 Channel。
func NewRabbitMQ(ctx context.Context, cfg RabbitMQConfig, logger *slog.Logger) (infra.Resource[*amqp.Connection], error) {
	// 补全默认值并校验配置。
	cfg.applyDefaults()
	if err := cfg.validate(); err != nil {
		return nil, err
	}

	// 接入进程级日志。
	configureRabbitMQLogging.Do(func() {
		amqp.SetLogger(slog.NewLogLogger(logger.With("component", "rabbitmq").Handler(), slog.LevelWarn))
	})

	urls := slices.Clone(cfg.URLs)
	if cfg.URL != "" {
		urls = []string{cfg.URL}
	}
	conn, err := dialRabbitMQ(ctx, urls, cfg.ConnectTimeout)
	if err != nil {
		return nil, err
	}

	// 启动上下文只控制首次连接。运行期重连由资源的 Close 终止。
	runCtx, cancel := context.WithCancel(context.Background()) // #nosec G118 -- rabbitMQResource.Close 调用 cancel。
	r := &rabbitMQResource{cancel: cancel, done: make(chan struct{})}
	r.conn.Store(conn)
	go r.maintain(runCtx, urls, cfg.ConnectTimeout, logger.With("component", "rabbitmq"))
	return r, nil
}

// dialRabbitMQ 按顺序尝试各节点，每次拨号和 AMQP 握手共用独立的超时。
func dialRabbitMQ(ctx context.Context, urls []string, timeout time.Duration) (*amqp.Connection, error) {
	var lastErr error
	for _, url := range urls {
		connectCtx, cancel := context.WithTimeout(ctx, timeout)
		deadline, _ := connectCtx.Deadline()
		var dialer net.Dialer
		var stopCancel func() bool
		conn, err := amqp.DialConfig(url, amqp.Config{
			Dial: func(network, addr string) (net.Conn, error) {
				socket, err := dialer.DialContext(connectCtx, network, addr)
				if err != nil {
					return nil, err
				}
				if err := socket.SetDeadline(deadline); err != nil {
					_ = socket.Close()
					return nil, err
				}
				stopCancel = context.AfterFunc(connectCtx, func() { _ = socket.Close() })
				return socket, nil
			},
		})
		if stopCancel != nil && !stopCancel() && err == nil {
			_ = conn.CloseDeadline(time.Now().Add(defaultRabbitMQCloseTimeout))
			err = connectCtx.Err()
		}
		if err == nil {
			if connectCtx.Err() == nil && !conn.IsClosed() {
				cancel()
				return conn, nil
			}
			_ = conn.CloseDeadline(time.Now().Add(defaultRabbitMQCloseTimeout))
			err = amqp.ErrClosed
		}
		if ctxErr := connectCtx.Err(); ctxErr != nil {
			err = ctxErr
		}
		cancel()
		lastErr = err
		if ctx.Err() != nil {
			return nil, fmt.Errorf("connect rabbitmq: %w", ctx.Err())
		}
	}
	return nil, fmt.Errorf("connect rabbitmq: %w", lastErr)
}

// 只由一个后台任务负责重连，探针和 Client 不等待网络操作。
func (r *rabbitMQResource) maintain(ctx context.Context, urls []string, timeout time.Duration, logger *slog.Logger) {
	defer close(r.done)
	for {
		closed := r.Client().NotifyClose(make(chan *amqp.Error, 1))
		select {
		case <-ctx.Done():
			return
		case <-closed:
			logger.Warn("rabbitmq connection lost")
		}
		delay := time.Second
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
			}
			conn, err := dialRabbitMQ(ctx, urls, timeout)
			if err == nil {
				r.conn.Store(conn)
				logger.Info("rabbitmq reconnected")
				break
			}
			if ctx.Err() != nil {
				return
			}
			delay = min(reconnectMultiplier*delay, maxReconnectDelay)
			logger.Warn("rabbitmq reconnect failed", "error", err, "retry_in", delay)
		}
	}
}

// Client implements [infra.Resource.Client].
// 恢复期间返回上一次已关闭的连接，握手完成后才发布新连接。
func (r *rabbitMQResource) Client() *amqp.Connection { return r.conn.Load() }

// Close implements [infra.Resource.Close].
func (r *rabbitMQResource) Close() error {
	r.closeOnce.Do(func() {
		r.cancel()
		// 等待重连退出，确保即使在握手成功的同时关闭也会释放最新连接。
		<-r.done
		err := r.Client().CloseDeadline(time.Now().Add(defaultRabbitMQCloseTimeout))
		if !errors.Is(err, amqp.ErrClosed) {
			r.closeErr = err
		}
	})
	return r.closeErr
}

// Ping implements [infra.Resource.Ping].
func (r *rabbitMQResource) Ping(ctx context.Context) error {
	if r.Client().IsClosed() {
		return amqp.ErrClosed
	}
	return ctx.Err()
}
