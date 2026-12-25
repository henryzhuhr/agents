# 示例索引

在 [go-app-skeleton](../assets/go-app-skeleton/README.md) 运行示例。只打开当前修改涉及的入口和实现。

| 任务 | 入口 |
| --- | --- |
| HTTP 启动与配置 | [main](../assets/go-app-skeleton/cmd/api/main.go) · [配置](../assets/go-app-skeleton/internal/config/config.go) · [样例](../assets/go-app-skeleton/configs/config.example.yaml) |
| 资源与停机 | [应用](../assets/go-app-skeleton/internal/app/api.go) · [装配](../assets/go-app-skeleton/internal/app/resources.go) · [通用资源](../assets/go-app-skeleton/internal/infra/resources.go) |
| Gin | [HTTP 服务](../assets/go-app-skeleton/internal/server/http.go) · [路由](../assets/go-app-skeleton/internal/server/http/router/api.go) · [探针](../assets/go-app-skeleton/internal/server/http/router/health.go) |
| gRPC | [独立入口](../assets/go-app-skeleton/cmd/grpc/main.go) · [共用服务](../assets/go-app-skeleton/internal/server/grpc/server.go) · [契约](../assets/go-app-skeleton/pkg/grpc/user/v1/user.proto) |
| 日志 | [日志库](../assets/go-app-skeleton/pkg/logger/README.md) · [Gin 中间件](../assets/go-app-skeleton/pkg/middleware/gin/) |

## 用户查询

[HTTP Handler](../assets/go-app-skeleton/internal/server/http/handler/user/profile.go) 和 [RPC Handler](../assets/go-app-skeleton/internal/server/grpc/handler/user/profile.go) 使用同一个 [ProfileService 与 Reader](../assets/go-app-skeleton/internal/service/user/profile.go)。默认实现为[内存用户](../assets/go-app-skeleton/internal/store/memory/user.go)。只在需要持久化时查看 [MySQL 仓储](../assets/go-app-skeleton/internal/store/user.go)和[用户表](../assets/go-app-skeleton/migrations/001_create_user.sql)。
