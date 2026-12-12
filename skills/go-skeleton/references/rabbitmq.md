# RabbitMQ：通用连接与业务发布分开

`mq.NewRabbitMQ(ctx, cfg, logger)` 返回 `infra.Resource[*amqp.Connection]`，启动时完成 AMQP 握手。就绪探针检查连接是否已被驱动标记为关闭，驱动通过心跳检测连接中断。发布者和消费者通过 `Client().Channel()` 创建各自负责的 Channel，先关闭 Channel，再关闭共享连接。详见 [RabbitMQ 实现](../assets/gin-service-template/internal/infra/mq/rabbitmq.go)。

RabbitMQ 可通过 `url` 配置单个节点或负载均衡入口，也可通过 `urls` 配置多个节点，启动时按顺序连接，单节点的超时由 `connect_timeout` 控制。启动时全部节点失败会返回错误。运行中断线后，资源管理器等待 1 秒再按相同顺序重连，每轮全部失败后等待时间翻倍，最多 30 秒。探针不发起拨号，直至新连接完成 AMQP 握手才恢复就绪。关闭资源会中止重连并释放最后一个连接。

`Client()` 在重连期间返回已关闭的旧连接，重连成功后返回新连接。已持有的连接和 Channel 不会自动切换。业务侧需重新获取连接，重建 Channel、发布者和消费者，并处理未确认的消息。

实现业务投递时再查[发布与确认示例](rabbitmq-publish.md)。
