# Redis 接入

按需在 `infra.redis` 启用[客户端](../assets/go-app-skeleton/internal/infra/cache/redis.go)，只配置所选模式的连接参数。`ping_timeout` 默认 3 秒，覆盖启动时的节点发现、握手和 PING。三种模式在启动取消时都会关闭正在握手的连接。启动成功后，重连和业务读写使用各自的超时。

| mode | 配置 |
| --- | --- |
| standalone（默认） | 用 url 指定地址、认证和非负库编号，如 `redis://127.0.0.1:16379/0` |
| cluster | 用 addrs 配置种子节点，只支持 DB 0。拓扑刷新间隔默认 1 秒，见[配置和验证](../assets/go-app-skeleton/README.md#redis-cluster)。单次 PING 不代表所有节点健康 |
| sentinel | 用 addrs 和 master_name，可配置非负 db。sentinel_username、sentinel_password 单独用于哨兵认证 |

单机 URL 的重试、读写超时和连接池参数见[模板配置](../assets/go-app-skeleton/README.md#其他依赖)。使用 `addrs` 时只填写主机和端口，认证信息使用独立字段。模板只管理连接与探针。增加缓存时，把键、序列化、TTL 和失效策略放在业务适配器中。

## 需要缓存查询时

- 明确允许的陈旧时间，校验命中数据的身份和必需字段。无效数据按未命中处理，回源成功后再更新缓存。
- 读写和重试共用短期限，预留回源时间。允许降级时，在读取故障后用原请求上下文查询主存储，避免再次等待故障客户端。缓存写入失败不覆盖成功的查询结果。
- 有写入时定义失效机制，考虑并发旧值回填。测试缺失、格式错误、超时、回源失败和更新。缓存可降级时才调整[就绪策略](infrastructure.md)。
