package cache

import (
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"math"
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
	defaultClusterStateReloadInterval = time.Second
	defaultRedisMode                  = "standalone"
	defaultRedisURL                   = "redis://127.0.0.1:6379/0"
	defaultRedisPingTimeout           = 3 * time.Second
	redisTCPKeepAlive                 = 5 * time.Minute // 与 go-redis 默认拨号器保持一致。
)

type RedisConfig struct {
	Mode                       string
	URL                        string
	Addrs                      []string
	MasterName                 string
	Username                   string
	Password                   string
	SentinelUsername           string
	SentinelPassword           string
	DB                         int
	PingTimeout                time.Duration
	ClusterStateReloadInterval time.Duration
}

// applyDefaults 设置默认模式、探测超时和集群拓扑刷新间隔。
func (c *RedisConfig) applyDefaults() {
	if c.Mode == "" {
		c.Mode = defaultRedisMode
	}
	if c.Mode == defaultRedisMode && c.URL == "" {
		c.URL = defaultRedisURL
	}
	if c.Mode == "cluster" && c.ClusterStateReloadInterval == 0 {
		c.ClusterStateReloadInterval = defaultClusterStateReloadInterval
	}
	if c.PingTimeout <= 0 {
		c.PingTimeout = defaultRedisPingTimeout
	}
}

// validate 在安装进程级日志前校验配置。单节点模式同时返回解析好的连接参数。
func (c RedisConfig) validate() (*redis.Options, error) {
	if c.ClusterStateReloadInterval < 0 {
		return nil, fmt.Errorf("infra.redis.cluster_state_reload_interval must not be negative")
	}
	if c.Mode != "cluster" && c.ClusterStateReloadInterval != 0 {
		return nil, fmt.Errorf("infra.redis.cluster_state_reload_interval requires cluster mode")
	}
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
		// -1 只禁用重试，更小的值会让驱动跳过首次命令并返回 nil。
		if options.MaxRetries < -1 {
			return nil, fmt.Errorf("invalid infra.redis.url: max_retries must be at least -1")
		}
		// 解析后的 -1 仍允许设置 Context 截止时间，更小的值会跳过套接字期限。
		if options.ReadTimeout < -1 || options.WriteTimeout < -1 {
			return nil, fmt.Errorf("invalid infra.redis.url: read_timeout and write_timeout must allow context deadlines")
		}
		// 驱动按 int32 构造连接池，非法容量会在 NewClient 中触发 panic。
		for _, n := range []int{options.PoolSize, options.MinIdleConns, options.MaxIdleConns, options.MaxActiveConns} {
			if n < 0 || n > math.MaxInt32 {
				return nil, fmt.Errorf("invalid infra.redis.url: pool counts must be non-negative int32 values")
			}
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
	dialer := &net.Dialer{KeepAlive: redisTCPKeepAlive}
	startup := &redisStartup{dialer: dialer.DialContext}
	startup.ctx.Store(&pingCtx)
	var client redis.UniversalClient
	switch cfg.Mode {
	case "standalone":
		dialer.Timeout = options.DialTimeout
		if options.TLSConfig != nil {
			// rediss 的 TLS 握手也需要响应拨号上下文的取消。
			startup.dialer = (&tls.Dialer{NetDialer: dialer, Config: options.TLSConfig}).DialContext
		}
		options.Dialer = startup.dial
		client = redis.NewClient(options)
	case "cluster":
		client = redis.NewClusterClient(&redis.ClusterOptions{
			ClusterStateReloadInterval: cfg.ClusterStateReloadInterval,
			Addrs:                      cfg.Addrs,
			Username:                   cfg.Username,
			Password:                   cfg.Password,
			Dialer:                     startup.dial,
			ContextTimeoutEnabled:      true,
		})
	case "sentinel":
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
	if err == nil {
		// 成功后解除启动限制，保留已建立的连接和运行期重连能力。
		startup.ctx.Store(nil)
	}
	if ctxErr := pingCtx.Err(); ctxErr != nil {
		err = ctxErr
	} else if deadline, ok := pingCtx.Deadline(); ok && !time.Now().Before(deadline) {
		// 同一期限的套接字读超时可能先于上下文定时器返回。
		err = context.DeadlineExceeded
	}
	if err != nil {
		cancel()
		_ = resource.Close()
		return nil, fmt.Errorf("ping redis: %w", err)
	}
	return resource, nil
}

// go-redis 连接池独立拨号。启动时同时遵守连接池的拨号超时和探测的取消信号。
type redisStartup struct {
	ctx    atomic.Pointer[context.Context]
	dialer redis.DialHook
}

// Sentinel 发现主节点期间持有 Close 也需要的锁，需将启动期限传入发现过程。
func (s *redisStartup) DialHook(next redis.DialHook) redis.DialHook {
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

func (s *redisStartup) dial(ctx context.Context, network, addr string) (net.Conn, error) {
	startup := s.ctx.Load()
	if startup == nil {
		return s.dialer(ctx, network, addr)
	}
	if err := (*startup).Err(); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	stop := context.AfterFunc(*startup, func() {
		if s.ctx.Load() != nil {
			cancel()
		}
	})
	defer stop()
	conn, err := s.dialer(ctx, network, addr)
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

func (*redisStartup) ProcessHook(next redis.ProcessHook) redis.ProcessHook { return next }

func (*redisStartup) ProcessPipelineHook(next redis.ProcessPipelineHook) redis.ProcessPipelineHook {
	return next
}

// Client implements [infra.Resource.Client].
func (r *redisResource) Client() redis.UniversalClient { return r.client }

// Close implements [infra.Resource.Close].
func (r *redisResource) Close() error { return r.client.Close() }

// Ping implements [infra.Resource.Ping].
func (r *redisResource) Ping(ctx context.Context) error { return r.client.Ping(ctx).Err() }
