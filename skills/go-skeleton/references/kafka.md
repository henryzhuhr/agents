# Kafka：客户端与业务消息分开

`mq.NewKafka(ctx, cfg, logger, opts...)` 返回 `infra.Resource[*kgo.Client]`，启动时向 broker 请求元数据。发布方通过 `Client().ProduceSync(ctx, record).FirstErr()` 发送记录；消费方可以构造带 `kgo.ConsumerGroup` 和 `kgo.ConsumeTopics` 的客户端。topic、序列化、提交 offset 和重试策略由业务消息适配器维护。模板的 API 进程只初始化客户端，后台消费按用例装配。详见 [Kafka 实现](../assets/gin-service-template/internal/infra/mq/kafka.go) 和 [franz-go 文档](https://github.com/twmb/franz-go)。

涉及业务发布、消费和重试时，见[消息代码归属](messaging.md)。
