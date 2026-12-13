# MySQL 连接

需要真实持久化时才选择。按[配置样例](../assets/gin-service-template/configs/config.example.yaml)启用 `infra.mysql`，填写 host、user 和 database，端口默认 3306。示例 Compose 对外映射到 127.0.0.1:3307。

- [NewMySQL](../assets/gin-service-template/internal/infra/database/mysql.go) 校验参数、构建驱动配置与 GORM 连接池，使用有期限的 Ping 验证。Client 复用现有连接，Close 由装配者负责。默认值和覆盖项见[模板的 MySQL 配置](../assets/gin-service-template/README.md#mysql)。
- 业务期限限制整次查询。驱动的 `timeout`、`readTimeout`、`writeTimeout` 分别限制拨号和单次读写。负值拒绝，零值取有限默认值。长任务或迁移按需使用独立连接策略。
- [API 资源装配](../assets/gin-service-template/internal/app/resources.go) 仅对 API 池设置默认元数据锁等待上限 2 秒，显式参数优先。驱动超时不保证写入已回滚，写操作见[事务](transactions.md)。
- GORM 不记录 SQL 原文和参数。用 `errors.Is/As` 判断原因，驱动错误在数据库边界提取错误码，协议入口只记录[安全摘要](../assets/gin-service-template/internal/diagnostic/error.go)。查询、映射和错误翻译见[仓储](store.md)，表变更见[迁移](migrations.md)。
