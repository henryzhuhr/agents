package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net"
	"time"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra"
	"example.com/gin-layout/internal/infra/cache"
	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/infra/mq"
	"example.com/gin-layout/internal/server"
	"example.com/gin-layout/internal/store"
	"example.com/gin-layout/internal/svc"
)

type App struct {
	httpServer *server.HTTP
	grpcServer *server.GRPC
	resources  *infra.Resources
	logger     *slog.Logger
}

const maxAPIServers = 2

// API 查询和下单的业务预算为 3 秒，给元数据锁等待预留更短的时限。
// 只设置 API 池的会话默认值，显式配置优先，其他进程使用独立策略。
func apiMySQLConfig(cfg config.MySQLConfig) database.MySQLConfig {
	params := map[string]string{"lock_wait_timeout": "2"}
	maps.Copy(params, cfg.Params)
	return database.MySQLConfig{
		Host:     cfg.Host,
		Port:     cfg.Port,
		User:     cfg.User,
		Password: cfg.Password,
		Database: cfg.Database,
		Params:   params,
		Pool: database.MySQLPool{
			MaxOpenConns:    cfg.Pool.MaxOpenConns,
			MaxIdleConns:    cfg.Pool.MaxIdleConns,
			ConnMaxLifetime: time.Duration(cfg.Pool.ConnMaxLifetime),
			PingTimeout:     time.Duration(cfg.Pool.PingTimeout),
		},
	}
}

func New(cfg config.Config, logger *slog.Logger) (_ *App, err error) {
	if cfg.User.CacheEnabled && cfg.Infra.Redis == nil {
		return nil, fmt.Errorf("user.cache_enabled requires infra.redis")
	}
	ctx := context.Background()
	resources := &infra.Resources{}
	defer func() {
		if err != nil {
			if closeErr := resources.Close(); closeErr != nil {
				err = errors.Join(err, closeErr)
			}
		}
	}()

	db, err := database.NewMySQL(ctx, apiMySQLConfig(cfg.Infra.MySQL), logger)
	if err != nil {
		return nil, err
	}
	resources.Add("mysql", db, db.Ping, infra.Critical)
	const schemaTimeout = 3 * time.Second
	checkCtx, cancel := context.WithTimeout(ctx, schemaTimeout)
	defer cancel()
	if err := store.CheckSchema(checkCtx, db.Client()); err != nil {
		return nil, err
	}
	svcCtx := svc.NewServiceContext(logger, cfg, db.Client(), resources.Ping)
	if cfg.Infra.Redis != nil {
		redis, err := cache.NewRedis(ctx, cache.RedisConfig{
			Mode:             cfg.Infra.Redis.Mode,
			URL:              cfg.Infra.Redis.URL,
			Addrs:            cfg.Infra.Redis.Addrs,
			MasterName:       cfg.Infra.Redis.MasterName,
			Username:         cfg.Infra.Redis.Username,
			Password:         cfg.Infra.Redis.Password,
			SentinelUsername: cfg.Infra.Redis.SentinelUsername,
			SentinelPassword: cfg.Infra.Redis.SentinelPassword,
			DB:               cfg.Infra.Redis.DB,
			PingTimeout:      time.Duration(cfg.Infra.Redis.PingTimeout),
		}, logger)
		if err != nil {
			return nil, err
		}
		// 用户资料缓存可以回源 MySQL；其他 Redis 用途应按业务重新评估。
		redisDependency := infra.Critical
		if cfg.User.CacheEnabled {
			redisDependency = infra.Degradable
		}
		resources.Add("redis", redis, redis.Ping, redisDependency)
		if cfg.User.CacheEnabled {
			svcCtx.Store.User = store.NewCachedUserStore(svcCtx.Store.User, redis.Client(), logger)
		}
	}
	if cfg.Infra.Kafka != nil {
		kafka, err := mq.NewKafka(ctx, mq.KafkaConfig{
			Brokers:     cfg.Infra.Kafka.Brokers,
			PingTimeout: time.Duration(cfg.Infra.Kafka.PingTimeout),
		}, logger)
		if err != nil {
			return nil, err
		}
		resources.Add("kafka", kafka, kafka.Ping, infra.Critical)
	}
	if cfg.Infra.RabbitMQ != nil {
		rabbitMQ, err := mq.NewRabbitMQ(ctx, mq.RabbitMQConfig{
			URL:            cfg.Infra.RabbitMQ.URL,
			URLs:           cfg.Infra.RabbitMQ.URLs,
			ConnectTimeout: time.Duration(cfg.Infra.RabbitMQ.ConnectTimeout),
		}, logger)
		if err != nil {
			return nil, err
		}
		resources.Add("rabbitmq", rabbitMQ, rabbitMQ.Ping, infra.Critical)
	}

	httpServer, err := server.NewHTTP(cfg.HTTP.Addr, svcCtx)
	if err != nil {
		return nil, err
	}
	var grpcServer *server.GRPC
	if cfg.GRPC.Addr != "" {
		grpcServer = server.NewGRPC(cfg.GRPC.Addr, svcCtx)
	}
	return &App{
		httpServer: httpServer,
		grpcServer: grpcServer,
		resources:  resources,
		logger:     logger,
	}, nil
}

func (a *App) Run(ctx context.Context) (err error) {
	defer func() {
		if closeErr := a.resources.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	// 两个地址都监听成功后才开始服务，任一绑定失败都会释放已创建的监听器。
	httpListener, err := a.httpServer.Listen()
	if err != nil {
		return err
	}
	defer func() { _ = httpListener.Close() }()

	var grpcListener net.Listener
	if a.grpcServer != nil {
		grpcListener, err = a.grpcServer.Listen()
		if err != nil {
			return err
		}
		defer func() { _ = grpcListener.Close() }()
	}

	stopped := make(chan error, maxAPIServers)
	running := 1
	go func() { stopped <- a.httpServer.Serve(httpListener) }()
	a.logger.Info("API listening", "addr", httpListener.Addr().String())
	if grpcListener != nil {
		running++
		go func() { stopped <- a.grpcServer.Serve(grpcListener) }()
		a.logger.Info("gRPC listening", "addr", grpcListener.Addr().String())
	}

	var serveErr error
	select {
	case serveErr = <-stopped:
		running--
	case <-ctx.Done():
	}
	shutdownErr := a.shutdown()
	for range running {
		serveErr = errors.Join(serveErr, <-stopped)
	}
	return errors.Join(serveErr, shutdownErr)
}

const shutdownTimeout = 15 * time.Second

func (a *App) shutdown() error {
	a.logger.Info("shutting down API servers")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var grpcStopped chan error
	if a.grpcServer != nil {
		grpcStopped = make(chan error, 1)
		go func() { grpcStopped <- a.grpcServer.Shutdown(ctx) }()
	}

	shutdownErr := a.httpServer.Shutdown(ctx)
	if grpcStopped != nil {
		shutdownErr = errors.Join(shutdownErr, <-grpcStopped)
	}
	a.logger.Info("API servers stopped")
	return shutdownErr
}
