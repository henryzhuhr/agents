package cache

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/redis/go-redis/v9"

	"example.com/gin-layout/internal/infra"
)

const (
	defaultRedisMode        = "standalone"
	defaultRedisURL         = "redis://127.0.0.1:6379/0"
	defaultRedisPingTimeout = 3 * time.Second
)

type RedisConfig struct {
	Mode             string
	URL              string
	Addrs            []string
	MasterName       string
	Username         string
	Password         string
	SentinelUsername string
	SentinelPassword string
	DB               int
	PingTimeout      time.Duration
}

// applyDefaults 设置默认模式和探测超时。
func (c *RedisConfig) applyDefaults() {
	if c.Mode == "" {
		c.Mode = defaultRedisMode
	}
	if c.Mode == defaultRedisMode && c.URL == "" {
		c.URL = defaultRedisURL
	}
	if c.PingTimeout <= 0 {
		c.PingTimeout = defaultRedisPingTimeout
	}
}

// validate 在安装进程级日志前校验配置。单节点模式同时返回解析好的连接参数。
func (c RedisConfig) validate() (*redis.Options, error) {
	switch c.Mode {
	case "standalone":
		if len(c.Addrs) != 0 || c.MasterName != "" || c.Username != "" || c.Password != "" || c.SentinelUsername != "" || c.SentinelPassword != "" || c.DB != 0 {
			return nil, fmt.Errorf("standalone redis uses url for connection settings")
		}
		options, err := redis.ParseURL(c.URL)
		// go-redis 对非正数跳过 SELECT，负数会意外连到 DB 0。
		if err != nil || options.DB < 0 {
			return nil, fmt.Errorf("invalid infra.redis.url")
		}
		options.ContextTimeoutEnabled = true
		return options, nil
	case "cluster", "sentinel":
		if c.URL != "" || len(c.Addrs) == 0 {
			return nil, fmt.Errorf("redis %s requires addrs and does not use url", c.Mode)
		}
		for _, addr := range c.Addrs {
			host, port, err := net.SplitHostPort(addr)
			number, portErr := strconv.ParseUint(port, 10, 16)
			if err != nil || host == "" || strings.ContainsAny(host, "@/\\?# \r\n\t") || portErr != nil || number == 0 {
				return nil, fmt.Errorf("invalid infra.redis.addrs")
			}
		}
		if c.DB < 0 {
			return nil, fmt.Errorf("infra.redis.db must not be negative")
		}
		if c.Mode == "cluster" && (c.DB != 0 || c.MasterName != "" || c.SentinelUsername != "" || c.SentinelPassword != "") {
			return nil, fmt.Errorf("redis cluster does not support db or sentinel settings")
		}
		if c.Mode == "sentinel" && c.MasterName == "" {
			return nil, fmt.Errorf("redis sentinel requires master_name")
		}
	default:
		return nil, fmt.Errorf("unsupported infra.redis.mode")
	}
	return nil, nil
}

type redisResource struct {
	client redis.UniversalClient
}

var _ infra.Resource[redis.UniversalClient] = (*redisResource)(nil)

var configureRedisLogging sync.Once

type redisLogger struct {
	logger *slog.Logger
}

func (l redisLogger) Printf(ctx context.Context, format string, args ...any) {
	l.logger.WarnContext(ctx, fmt.Sprintf(format, args...))
}

// NewRedis 创建并验证 Redis 客户端。URL 为空时使用本地默认地址。
func NewRedis(ctx context.Context, cfg RedisConfig, logger *slog.Logger) (infra.Resource[redis.UniversalClient], error) {
	// 补全默认值并校验配置。
	cfg.applyDefaults()
	options, err := cfg.validate()
	if err != nil {
		return nil, err
	}

	// 接入进程级日志。
	configureRedisLogging.Do(func() {
		redis.SetLogger(redisLogger{
			logger: logger.With("component", "redis"),
		})
	})

	// 创建客户端并在启动时探测，失败时释放资源。
	pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancel()
	var client redis.UniversalClient
	var startup *sentinelStartup
	switch cfg.Mode {
	case "standalone":
		client = redis.NewClient(options)
	case "cluster":
		client = redis.NewClusterClient(&redis.ClusterOptions{
			Addrs:                 cfg.Addrs,
			Username:              cfg.Username,
			Password:              cfg.Password,
			ContextTimeoutEnabled: true,
		})
	case "sentinel":
		startup = &sentinelStartup{}
		startup.ctx.Store(&pingCtx)
		client = redis.NewFailoverClient(&redis.FailoverOptions{
			MasterName:            cfg.MasterName,
			SentinelAddrs:         cfg.Addrs,
			Username:              cfg.Username,
			Password:              cfg.Password,
			SentinelUsername:      cfg.SentinelUsername,
			SentinelPassword:      cfg.SentinelPassword,
			DB:                    cfg.DB,
			Dialer:                startup.dial,
			ContextTimeoutEnabled: true,
		})
		client.AddHook(startup)
	}
	resource := &redisResource{client: client}
	err = resource.Ping(pingCtx)
	if err == nil && startup != nil {
		// 成功后解除启动限制，保留已建立的连接和运行期重连能力。
		startup.ctx.Store(nil)
		err = pingCtx.Err()
	}
	if err != nil {
		cancel()
		_ = resource.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return resource, nil
}

// go-redis 连接池独立拨号，发现主节点期间持有 Close 也需要的锁。
// DialHook 限制整个发现过程，dial 负责中断已连接的哨兵和主节点握手。
type sentinelStartup struct {
	ctx atomic.Pointer[context.Context] // 启动成功后置空，后续拨号使用驱动的上下文。
}

func (s *sentinelStartup) DialHook(next redis.DialHook) redis.DialHook {
	return func(ctx context.Context, network, addr string) (net.Conn, error) {
		if startup := s.ctx.Load(); startup != nil {
			ctx = *startup
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		return next(ctx, network, addr)
	}
}

func (s *sentinelStartup) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	dial := redis.NewDialer(&redis.Options{})
	startup := s.ctx.Load()
	if startup == nil {
		return dial(ctx, network, addr)
	}
	conn, err := dial(*startup, network, addr)
	if err == nil {
		// 提前取消时，已在等待握手响应的套接字不会自动感知 ctx.Done()。
		context.AfterFunc(*startup, func() {
			if s.ctx.Load() != nil {
				_ = conn.Close()
			}
		})
	}
	return conn, err
}

func (*sentinelStartup) ProcessHook(next redis.ProcessHook) redis.ProcessHook { return next }

func (*sentinelStartup) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

// Client implements [infra.Resource.Client].
func (r *redisResource) Client() redis.UniversalClient { return r.client }

// Close implements [infra.Resource.Close].
func (r *redisResource) Close() error { return r.client.Close() }

// Ping implements [infra.Resource.Ping].
func (r *redisResource) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
