package app

import (
	"context"
	"log/slog"
	"maps"
	"time"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra"
	"example.com/gin-layout/internal/infra/cache"
	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/infra/mq"
	"example.com/gin-layout/internal/service/user"
	"example.com/gin-layout/internal/store"
	"example.com/gin-layout/internal/store/memory"
)

// 启动失败或服务停止时，调用方负责关闭已登记的资源。
func openResources(ctx context.Context, cfg config.InfraConfig, logger *slog.Logger, resources *infra.Resources) (user.Reader, error) {
	var users user.Reader
	if cfg.MySQL == nil {
		users = memory.DemoUsers()
	} else {
		db, err := database.NewMySQL(ctx, apiMySQLConfig(*cfg.MySQL), logger)
		if err != nil {
			return nil, err
		}
		resources.Add("mysql", db, db.Ping, infra.Critical)
		users = store.NewUserStore(db.Client())
	}
	if cfg.Redis != nil {
		redis, err := cache.NewRedis(ctx, apiRedisConfig(*cfg.Redis), logger)
		if err != nil {
			return nil, err
		}
		resources.Add("redis", redis, redis.Ping, infra.Critical)
	}
	if cfg.Kafka != nil {
		kafka, err := mq.NewKafka(ctx, mq.KafkaConfig{
			Brokers:     cfg.Kafka.Brokers,
			PingTimeout: time.Duration(cfg.Kafka.PingTimeout),
		}, logger)
		if err != nil {
			return nil, err
		}
		resources.Add("kafka", kafka, kafka.Ping, infra.Critical)
	}
	if cfg.RabbitMQ != nil {
		rabbitMQ, err := mq.NewRabbitMQ(ctx, mq.RabbitMQConfig{
			URL:            cfg.RabbitMQ.URL,
			URLs:           cfg.RabbitMQ.URLs,
			ConnectTimeout: time.Duration(cfg.RabbitMQ.ConnectTimeout),
		}, logger)
		if err != nil {
			return nil, err
		}
		resources.Add("rabbitmq", rabbitMQ, rabbitMQ.Ping, infra.Critical)
	}
	return users, nil
}

// API 查询的业务预算为 3 秒，给元数据锁等待预留更短的时限。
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

func apiRedisConfig(cfg config.RedisConfig) cache.RedisConfig {
	return cache.RedisConfig{
		Mode:                       cfg.Mode,
		URL:                        cfg.URL,
		Addrs:                      cfg.Addrs,
		MasterName:                 cfg.MasterName,
		Username:                   cfg.Username,
		Password:                   cfg.Password,
		SentinelUsername:           cfg.SentinelUsername,
		SentinelPassword:           cfg.SentinelPassword,
		DB:                         cfg.DB,
		PingTimeout:                time.Duration(cfg.PingTimeout),
		ClusterStateReloadInterval: time.Duration(cfg.ClusterStateReloadInterval),
	}
}
