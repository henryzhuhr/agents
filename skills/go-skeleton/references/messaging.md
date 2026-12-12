# 消息代码归属

- 按需新增 `internal/messaging/`，存放业务消息的发布适配器，例如 `order_publisher.go`；业务事件结构可放 `internal/event/`。队列名称、路由键、消息编解码与具体客户端操作属于消息适配器，平台连接包不承载订单等业务流程。
- Service 在消费方定义需要的发布接口，例如 `OrderEventPublisher`，由 `app` 注入具体实现；HTTP Handler 不直接向消息队列发布业务消息。
- 消费入口放 `internal/consumer/`，例如 `order.go`，负责解码、校验消息、调用 Service，并根据处理结果执行所选客户端支持的确认或提交操作。消费者不依赖 Gin，也不复用 HTTP DTO 作为消息契约。
- 需要独立运行或扩缩容时增加 `cmd/worker/main.go`；与 API 同进程运行时由 `app` 统一启动和停止消费任务。退出时先停止接收新任务、等待在途处理和待发送消息完成，再关闭依赖客户端，并设置等待超时。
- 涉及消息处理时明确幂等、失败重试和失败消息去向；不要假设只投递一次。数据库写入与发布消息需要一致性保证时，按业务选择 outbox 等方案，不把普通数据库事务当作跨数据库与消息队列的原子事务。

确定客户端后再查 [Kafka](kafka.md) 或 [RabbitMQ](rabbitmq.md)。
