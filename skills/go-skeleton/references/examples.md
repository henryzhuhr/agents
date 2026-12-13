# 示例索引

在 [gin-service-template](../assets/gin-service-template/README.md) 运行示例。只打开当前修改涉及的入口和实现。

| 任务 | 入口 |
| --- | --- |
| HTTP 启动与配置 | [main](../assets/gin-service-template/cmd/api/main.go) · [配置](../assets/gin-service-template/internal/config/config.go) · [样例](../assets/gin-service-template/configs/config.example.yaml) |
| 资源与停机 | [应用](../assets/gin-service-template/internal/app/api.go) · [装配](../assets/gin-service-template/internal/app/resources.go) · [通用资源](../assets/gin-service-template/internal/infra/resources.go) |
| Gin | [HTTP 服务](../assets/gin-service-template/internal/server/http.go) · [路由](../assets/gin-service-template/internal/server/http/router/api.go) · [探针](../assets/gin-service-template/internal/server/http/router/health.go) |
| gRPC | [独立入口](../assets/gin-service-template/cmd/grpc/main.go) · [共用服务](../assets/gin-service-template/internal/server/grpc/server.go) · [契约](../assets/gin-service-template/pkg/grpc/user/v1/user.proto) |
| 日志 | [日志库](../assets/gin-service-template/pkg/logger/README.md) · [Gin 中间件](../assets/gin-service-template/pkg/middleware/gin/) |

## 用户查询

[HTTP Handler](../assets/gin-service-template/internal/server/http/handler/user/profile.go) 和 [RPC Handler](../assets/gin-service-template/internal/server/grpc/handler/user/profile.go) 使用同一个 [ProfileService 与 Reader](../assets/gin-service-template/internal/service/user/profile.go)。默认实现为[内存用户](../assets/gin-service-template/internal/store/memory/user.go)。只在需要持久化时查看 [MySQL 仓储](../assets/gin-service-template/internal/store/user.go)和[用户表](../assets/gin-service-template/migrations/001_create_user.sql)。
