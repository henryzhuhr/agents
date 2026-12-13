# 外部资源与生命周期

默认用内存运行。先看实际依赖，只打开要使用的组件。

| 需求 | 参考 |
| --- | --- |
| MySQL 连接、超时、表映射 | [MySQL](mysql.md) |
| Redis 单机、集群、哨兵或缓存策略 | [Redis](redis.md) |
| 消息发布、消费与重试 | [消息边界](messaging.md)，再选 Kafka 或 RabbitMQ |

[资源接口](../assets/gin-service-template/internal/infra/resource.go)提供 Client、Ping、Close。按组件选取实现及测试。Kafka 和 RabbitMQ 同在 `infra/mq`，只需要一个时只取对应文件。MySQL 和 Kafka 还使用[错误摘要](../assets/gin-service-template/internal/diagnostic/error.go)。

构造函数校验自身配置并限时连接。凭据由部署方提供。实例日志使用应用的 slog 日志器，进程级日志钩子仅初始化一次。

[装配处](../assets/gin-service-template/internal/app/resources.go)将 YAML 转为组件配置，创建成功立即登记。只有显式启用的客户端才连接。模板将它们登记为关键依赖。若业务允许故障回退，可改为 Degradable 并测试降级行为。这不改变启动时必须连接成功的约定。

[资源集合](../assets/gin-service-template/internal/infra/resources.go)在同一探针期限内检查关键依赖。启动失败和停机均按登记逆序关闭并汇总错误。客户端由应用持有，使用方不自行关闭共享连接。
