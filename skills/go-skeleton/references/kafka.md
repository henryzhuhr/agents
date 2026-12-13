# Kafka 客户端

在 `infra.kafka.brokers` 中填写节点地址，不把凭据或 URL 参数拼进地址。需要认证时通过客户端选项独立配置。

[mq.NewKafka](../assets/gin-service-template/internal/infra/mq/kafka.go) 返回 `infra.Resource[*kgo.Client]`，启动时向 broker 请求元数据。模板只管理客户端。发布方可以调用 `Client().ProduceSync(ctx, record).FirstErr()`，消费方按需配置 `kgo.ConsumerGroup` 和 `kgo.ConsumeTopics`，参考 [franz-go 文档](https://github.com/twmb/franz-go)。

启动探测使用 `infra.kafka.ping_timeout`（默认 3 秒），就绪探测使用请求的剩余时间。每个客户端同时只执行一次底层探测。握手未结束时，后续探测的排队时间也计入各自的期限。业务请求的超时独立配置。

涉及业务发布、消费和重试时，见[消息代码归属](messaging.md)。
