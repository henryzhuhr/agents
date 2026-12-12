# MySQL：GORM 连接池

`config.Infra.MySQL` 提供 host/port/user/password/database/params 和连接池、Ping 超时。`NewMySQL` 校验必填项，补全端口、连接池参数和 Ping 超时的默认值，并用 `go-sql-driver/mysql` 的 `Config.FormatDSN()` 构造 DSN。示例使用 MySQL 8.4，关闭驱动的版本探测和 GORM 的自动 Ping，由带超时的 `PingContext` 检查连接。GORM 的实例日志器隐藏 SQL 文本，覆盖普通查询和 Scan 的日志路径。失败查询在 Debug 下记录耗时、行数和 MySQL 错误码，Error 由协议入口输出。表映射和 SQL 留在 Store。详见 [MySQL 实现](../assets/gin-service-template/internal/infra/database/mysql.go) 和 [GORM 文档](https://gorm.io/docs/)。

初始化和结构检查使用[脱敏错误](../assets/gin-service-template/internal/diagnostic/error.go)保留失败步骤、网络错误类别或 MySQL 错误码。用 `errors.Is/As` 检查原因，避免直接记下数据库名、驱动参数和 SQL。

按进程设置会话策略。模板的 [API 装配](../assets/gin-service-template/internal/app/api.go)为新连接默认设置 `lock_wait_timeout=2`，显式的 `infra.mysql.params.lock_wait_timeout` 优先。它限制单次元数据锁等待，业务仍需自己的 Context 期限。下面是通用连接示例，迁移与长任务按需配置独立的连接池。

```go
db, err := database.NewMySQL(ctx, database.MySQLConfig{
    Host: cfg.Infra.MySQL.Host,
    Port: cfg.Infra.MySQL.Port,
    User: cfg.Infra.MySQL.User,
    Password: cfg.Infra.MySQL.Password,
    Database: cfg.Infra.MySQL.Database,
    Params: cfg.Infra.MySQL.Params,
    Pool: database.MySQLPool{
        MaxOpenConns: cfg.Infra.MySQL.Pool.MaxOpenConns,
        MaxIdleConns: cfg.Infra.MySQL.Pool.MaxIdleConns,
        ConnMaxLifetime: time.Duration(cfg.Infra.MySQL.Pool.ConnMaxLifetime),
        PingTimeout: time.Duration(cfg.Infra.MySQL.Pool.PingTimeout),
    },
}, logger)
if err != nil {
	return err
}
svcCtx := svc.NewServiceContext(logger, cfg, db.Client(), db.Ping)
```

`NewMySQL` 返回 `infra.Resource[*gorm.DB]`。GORM 和 MySQL 驱动复用调用方传入的应用日志器。`app` 持有资源，并分别注入仓储使用的客户端和就绪探针使用的 `Ping` 方法。MySQL 通过同一个连接池执行 `PingContext`，由调用方控制超时。资源已关闭时，`Ping` 返回错误。只支持本地状态检查的实现，在资源仍打开时返回 `nil`。Store 通过 `WithContext` 传递请求上下文。启动后续步骤失败或服务退出时，由 `app` 调用资源的 `Close()`。
