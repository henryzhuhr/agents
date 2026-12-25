# Kafka

复制 [kafka_io.py](../assets/extensions/kafka/kafka_io.py) 到应用包，运行 `uv add aiokafka`。预先创建业务主题和同名加 .dead 的死信主题，给每个独立订阅者稳定的 group。启动前注入 KAFKA_BOOTSTRAP_SERVERS。示例使用本地明文连接。

```python
async with producer(servers) as client:
    await publish(client, "jobs", "order-42", {"id": 42})
await consume(servers, "jobs", "billing", handle, once=True)
```

常驻消费移除 once。处理函数签名为 async handle(event_id, payload)。确认发送成功后才返回。负载无效时记录日志并写入死信，处理成功或死信写入成功后提交当前分区的下一偏移量。处理失败退出，重启同组重新投递。单条处理总耗时需小于 max_poll_interval_ms。幂等生产者只处理发送重试，消费端按[消息处理](messaging.md)去重。

## 真实验证

仅在独立测试 Broker 上运行。将 [check_kafka.py](../assets/extensions/kafka/check_kafka.py) 放在 `src/` 之外（如项目根或临时目录），把脚本中的 `python_service` 替换为实际包名，验证后删除临时探针，避免打进 wheel。脚本创建并删除唯一测试主题，需要主题管理权限。

仅在独立的开发目录使用示例 Compose 文件，设置唯一的 `COMPOSE_PROJECT_NAME`，先确认回环端口空闲。需要本地服务时另取 [compose.yaml](../assets/extensions/kafka/compose.yaml)。清理时只针对该测试项目，临时数据卷确认可丢弃后用 `docker compose down -v`。

```sh
docker compose up -d --wait kafka
export KAFKA_BOOTSTRAP_SERVERS=127.0.0.1:19092
uv run --locked python check_kafka.py
docker compose down
```

检查同组重启后没有再次消费已成功事件，坏消息进入死信。临时探针与管理权限只用于开发。
