package mq

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/plugin/kslog"

	"example.com/gin-layout/internal/diagnostic"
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
	client   *kgo.Client
	inflight chan struct{}
}

var _ infra.Resource[*kgo.Client] = (*kafkaResource)(nil)

// NewKafka 创建 Kafka 客户端并验证 broker 可用。业务适配器可传入消费组等选项。
func NewKafka(ctx context.Context, cfg KafkaConfig, logger *slog.Logger, opts ...kgo.Opt) (infra.Resource[*kgo.Client], error) {
	// 补全默认配置。
	cfg.applyDefaults()
	// 客户端诊断会记录 broker 地址，禁止在地址中夹带凭据或 URL 参数。
	for _, broker := range cfg.Brokers {
		if broker == "" || strings.ContainsAny(broker, "@/\\?# \r\n\t") {
			return nil, fmt.Errorf("invalid infra.kafka.brokers")
		}
	}

	// 使用 broker 地址、日志器和调用方提供的选项创建客户端。
	opts = append([]kgo.Opt{
		kgo.SeedBrokers(cfg.Brokers...),
		kgo.WithLogger(kslog.New(logger.With("component", "kafka"))),
	}, opts...)
	client, err := kgo.NewClient(opts...)
	if err != nil {
		// 客户端参数解析错误可能包含输入的原值。
		return nil, diagnostic.Wrap("create kafka client", "invalid configuration", err)
	}

	// 在启动时探测 broker，失败时关闭客户端。
	resource := &kafkaResource{client: client, inflight: make(chan struct{}, 1)}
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
	// 关闭客户端会中断握手，等最后一次探测退出再交还资源。
	r.inflight <- struct{}{}
	<-r.inflight
	return nil
}

// Ping implements [infra.Resource.Ping].
func (r *kafkaResource) Ping(ctx context.Context) error {
	// 新连接的 ApiVersions 握手可能晚于调用方的期限结束。
	// 只允许一次底层探测在途，排队和等待结果共用调用方的期限。
	select {
	case r.inflight <- struct{}{}:
	case <-ctx.Done():
		return ctx.Err()
	}
	if err := ctx.Err(); err != nil {
		<-r.inflight
		return err
	}
	if r.client.Context().Err() != nil {
		<-r.inflight
		return kgo.ErrClientClosed
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		defer func() { <-r.inflight }()
		result <- r.client.Ping(ctx)
	}()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.client.Context().Done():
		return kgo.ErrClientClosed
	case err := <-result:
		return err
	}
}
