# RabbitMQ

复制 [rabbit_io.py](../assets/extensions/rabbitmq/rabbit_io.py) 到应用包，执行 `uv add aio-pika`。注入 AMQP_URL。新建持久工作队列时同时创建 .dead 队列并绑定死信路由。已有同名队列必须核对声明参数，避免与现有策略冲突。

```python
async with broker(url, "jobs") as (exchange, queue):
    await publish(exchange, queue.name, "order-42", {"id": 42})
    await consume(queue, handle, once=True)
```

常驻消费移除 once。生产侧使用持久消息、mandatory 和发布确认。消费者按预取 1 串行处理，成功才 ack。格式异常、连接失败或超时耗尽时记录日志并拒绝转入死信队列。其他处理异常向外传播，退出连接后未确认消息可重新投递。使用 robust 连接恢复拓扑，进程退出后由监督程序重启。业务重试与去重见[消息处理](messaging.md)。

## 真实验证

仅在独立测试 Broker 中，将 [check_rabbit.py](../assets/extensions/rabbitmq/check_rabbit.py) 放在 `src/` 之外（如项目根或临时目录），把脚本中的 `python_service` 替换为实际包名，验证后删除临时探针，避免打进 wheel。探针创建并删除唯一测试队列，验证成功处理及超时死信。

仅在独立的开发目录使用示例 Compose 文件，设置唯一的 `COMPOSE_PROJECT_NAME`，先确认回环端口空闲。需要本地服务时另取 [compose.yaml](../assets/extensions/rabbitmq/compose.yaml)，示例凭据仅限本机。清理时只针对该测试项目，临时数据卷确认可丢弃后用 `docker compose down -v`。

```sh
docker compose up -d --wait rabbitmq
export AMQP_URL=amqp://demo:local-demo@127.0.0.1:15673/
uv run --locked python check_rabbit.py
docker compose down
```
