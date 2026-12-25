# 消息代码归属

模板只管理客户端连接。选择 [Kafka](kafka.md) 或 [RabbitMQ](rabbitmq.md) 后，按实际用例增加消息处理。

- 发布接口由使用它的用例定义，装配层注入实现。队列、路由键、序列化和客户端调用留在 `internal/messaging/`。
- 消费入口放在 `internal/consumer/`。校验和解码消息后调用业务用例，不引入 HTTP Handler 或复用 HTTP 响应结构。
- 独立部署时使用 [Worker 入口](commands.md#常驻-worker)。同进程运行时由应用统一管理启动、排空和关闭。
- 明确幂等、重试上限和失败消息去向。需要数据库与消息一致时再评估事务发件箱等方案，覆盖重复投递与发布结果不确定的情况。
