# RabbitMQ 发布与确认

以下代码演示适配层，模板未内置订单发布者。连接断开后需[重新取得连接](rabbitmq.md)并重建 Channel 和发布者。

`internal/messaging/order_created.go` 决定业务队列与消息格式，不把订单概念写入 `infra/mq`。

```go
package messaging

import (
	"context"
	"encoding/json"

	amqp "github.com/rabbitmq/amqp091-go"
)

type OrderPublisher struct {
	channel *amqp.Channel
	queue   string
}

func NewOrderPublisher(channel *amqp.Channel) (*OrderPublisher, error) {
	queue, err := channel.QueueDeclare("order.created", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	return &OrderPublisher{channel: channel, queue: queue.Name}, nil
}

func (p *OrderPublisher) PublishCreated(ctx context.Context, orderID uint64) error {
	body, err := json.Marshal(struct {
		OrderID uint64 `json:"order_id"`
	}{OrderID: orderID})
	if err != nil {
		return err
	}
	return p.channel.PublishWithContext(ctx, "", p.queue, false, false, amqp.Publishing{
		ContentType:  "application/json",
		DeliveryMode: amqp.Persistent,
		Body:         body,
	})
}
```

需要消息发布时，在 `internal/service/order` 定义消费方接口，并扩展该用例的构造函数保存它；这些改动未预先加入示例：

```go
type CreatedPublisher interface {
	PublishCreated(ctx context.Context, orderID uint64) error
}
```

`app` 依次创建连接、业务发布适配器、Service，并将发布适配器作为上述接口传入。任何后续初始化失败，都释放前面已创建的资源。停止时先停止接收 HTTP 请求和新消费任务，等待在途业务处理及待发送消息完成，再关闭 Channel、AMQP 连接、Redis 和数据库；设置停机等待上限，并记录关闭错误。

此发布示例使用持久队列和持久消息，**没有实现 publisher confirms**；发布返回 `nil` 不代表消息已持久化或业务已消费。需要可靠发布时，还应处理 broker 确认、不可路由消息以及重试；数据库写入与消息发布的一致性需求可通过 outbox 等方案解决。

`amqp091-go v1.17.0` 的 `PublishWithContext` 在调用发布前检查 Context，进入 `Publish` 后的在途网络写入不会由该 Context 中断；应另外按客户端配置控制网络超时，使用其他版本时重新核对行为。[amqp091-go 官方 API](https://pkg.go.dev/github.com/rabbitmq/amqp091-go#Channel.PublishWithContext)

消费者放在 `internal/consumer`，使用手动确认，在业务处理成功后再 Ack；失败按业务要求进行有限重试或转入失败队列，处理重复投递的幂等性。发布确认与消费确认的含义不同。[RabbitMQ 官方确认机制说明](https://www.rabbitmq.com/docs/confirms)
