package mq

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kslog"

	"example.com/gin-layout/internal/infra"
)

const (
	defaultKafkaBroker      = "127.0.0.1:9092"
	defaultKafkaPingTimeout = 3 * time.Second
)

type KafkaConfig struct {
	Brokers     []string
	PingTimeout time.Duration
}

// applyDefaults 为未配置的 broker 地址和探测超时补全默认值。
func (c *KafkaConfig) applyDefaults() {
	if len(c.Brokers) == 0 {
		c.Brokers = []string{defaultKafkaBroker}
	}
	if c.PingTimeout <= 0 {
		c.PingTimeout = defaultKafkaPingTimeout
	}
}

type kafkaResource struct {
	client *kgo.Client
}

var _ infra.Resource[*kgo.Client] = (*kafkaResource)(nil)

// NewKafka 创建 Kafka 客户端并验证 broker 可用。业务适配器可传入消费组等选项。
func NewKafka(ctx context.Context, cfg KafkaConfig, logger *slog.Logger, opts ...kgo.Opt) (infra.Resource[*kgo.Client], error) {
	// 补全默认配置。
	cfg.applyDefaults()

	// 使用 broker 地址、日志器和调用方提供的选项创建客户端。
	opts = append([]kgo.Opt{
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.WithLogger(kslog.New(logger.With("component", "kafka"))),
	}, opts...)
	client, err := kgo.NewClient(opts...)
	if err != nil {
		return nil, fmt.Errorf("create kafka client: %w", err)
	}

	// 在启动时探测 broker，失败时关闭客户端。
	resource := &kafkaResource{client: client}
	pingCtx, cancel := context.WithTimeout(ctx, cfg.PingTimeout)
	defer cancel()
	if err := resource.Ping(pingCtx); err != nil {
		_ = resource.Close()
		return nil, fmt.Errorf("ping kafka: %w", err)
	}
	return resource, nil
}

// Client implements [infra.Resource.Client].
func (r *kafkaResource) Client() *kgo.Client { return r.client }

// Close implements [infra.Resource.Close].
func (r *kafkaResource) Close() error {
	r.client.Close()
	return nil
}

// Ping implements [infra.Resource.Ping].
func (r *kafkaResource) Ping(ctx context.Context) error { return r.client.Ping(ctx) }
