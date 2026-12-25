# RabbitMQ 发布与确认

只在需要可靠投递时引入。模板提供[连接和重连](rabbitmq.md)，业务侧负责 Channel、发布结果和消费确认。

## 发布

- 在独立 Channel 上声明所需拓扑。发布前启用 publisher confirms，关联每条消息的确认或拒绝。需要确认能否路由到队列时，额外处理 mandatory 发布和返回的消息。
- 发布调用返回成功不保证消息已持久化或消费者已执行。确认超时或连接中断时，先按结果未知处理，再按业务幂等约定重试。重连后重建 Channel 和确认监听。
- 模板使用的 amqp091-go v1.17.0 在调用 Publish 前检查 Context。已开始的网络写入不会被该 Context 中断，需另行控制网络超时。升级时核对 [PublishWithContext](https://pkg.go.dev/github.com/rabbitmq/amqp091-go#Channel.PublishWithContext) 的行为。

## 消费与停机

业务持久化成功后再手动确认，失败时执行有限重试或转入失败队列。消费端处理重复投递。参见 [RabbitMQ 确认机制](https://www.rabbitmq.com/docs/confirms)。

先停止接收任务，再限时等待在途业务和待确认消息，最后关闭 Channel 和连接。进程划分见[消息代码归属](messaging.md)。
