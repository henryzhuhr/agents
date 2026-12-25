# 新建 Gin 服务

先确定目标目录、module 路径和实际用例。在已有项目中按[渐进迁移](modules.md#已有项目迁移)增量接入。多服务先按[多服务布局](monorepo.md)确定各自边界。

## 新项目日志基线

1. 选取 [pkg/logger](../assets/go-app-skeleton/pkg/logger/) 和 [pkg/middleware/gin](../assets/go-app-skeleton/pkg/middleware/gin/)，保留相应测试。业务使用 `log/slog`，入口用 `logger.New` 创建日志器，所有退出路径都刷新日志。
2. 使用 `gin.New()`，依次注册 `ginmiddleware.RequestID()`、`ginmiddleware.AccessLog(log)`、`ginmiddleware.Recovery(log)`。框架诊断钩子只在需要时由入口[显式绑定](gin-logging.md)。
3. 最小服务只需进程入口、监听地址、HTTP 超时、探针和限时停机。无外部依赖时就绪检查不应连接数据库。参考 [HTTP 入口](http.md)。

## 按目标选取文件

[可运行模板](../assets/go-app-skeleton/README.md)用一个 Go module 维护各组件。完整复制时即使关闭配置也会编译客户端。生成项目时从实际入口选择源码，连同对应测试、配置与构建目标一起取舍。

| 需要什么 | 增加哪些内容 |
| --- | --- |
| 空 HTTP 骨架 | 保留上述基线和必要路由。无需示例 Handler、Service、Store、模型、迁移或协议生成代码 |
| 一个分层示例 | 加入[用户查询链路](examples.md#用户查询)，用 `memory.DemoUsers()` 注入 `user.Reader`。有真实用例时直接换成实际业务 |
| MySQL | [连接池](mysql.md)与实际仓储。仅保留用户示例时才需要它的表和开发数据 |
| gRPC | 按[独立或双协议](grpc.md)加入契约、服务和拦截器。只需 HTTP 时去掉 RPC 监听、装配、测试及生成目标 |
| Redis、Kafka 或 RabbitMQ | 只选用[需要的客户端](infrastructure.md)，同步裁剪资源登记、YAML 和 Compose |

只要 HTTP 和内存查询时，按[最小文件清单](http.md#提取内存查询示例)在入口直接装配。需要多个协议或外部依赖时再看[应用装配](assembly.md)。

## 换模块名

更新 `go.mod`、手写 Go 源码、测试、文档和 `.golangci.yml` 中的 gci 前缀。只在保留自定义协议时更新 `.proto` 的 `go_package` 并[重新生成](code-generation.md)。首次换名后用 `go mod tidy` 生成应用的 `go.sum`；保留协议生成工具时，按照代码生成说明单独初始化工具模块。没有自定义协议时省去 `pkg/grpc/` 及相关生成目标。保留所需隐藏文件，不复制本地凭据或临时产物。

## 验收

- 运行 `go mod tidy`、`go build ./...`、`go test ./...`、`go vet ./...` 和项目格式检查。模板使用 `make lint`。并发或生命周期变更补跑 `go test -race ./...`。
- 验证启动、探针、真实请求和停机，检查请求 ID、访问日志和异常恢复。仅在测试内注册 panic 路由。检查 `go.mod` 和[入口依赖](acceptance.md)，确认没有引入未选择的客户端。
- 项目 README 写明[启动参数](assembly.md#启动参数)和验证方式。使用配置文件时，验证默认路径与显式指定文件两种启动方式。需要真实 HTTP 端到端套件时再按 [pytest 布局](testing.md)创建。
