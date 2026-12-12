# 初始化与裁剪

新建服务时先确定目标目录、Go module、协议、业务用例和必需依赖。目标目录已有代码时，先核对同名文件和已有模块，按[现有结构](modules.md#已有项目迁移)增量集成。多个独立服务先按[多服务布局](monorepo.md)确定路径，再逐服务裁剪。仅规划单服务目录时看[布局说明](layout.md#顶层目录)。

## 新项目日志基线

1. 复用模板的 [pkg/logger](../assets/gin-service-template/pkg/logger/) 和 [pkg/middleware/gin](../assets/gin-service-template/pkg/middleware/gin/)，连同对应测试一起调整模块路径。业务代码使用标准库 `log/slog`。
2. 入口通过 `logger.New` 创建共享日志器，注入路由。启动失败和正常停机都要在退出前刷新并关闭日志。需要 Gin 框架诊断时再按[适配说明](gin-logging.md)绑定全局钩子。
3. 使用 `gin.New()`，按顺序注册 `ginmiddleware.RequestID()`、`ginmiddleware.AccessLog(log)`、`ginmiddleware.Recovery(log)`。访问日志在恢复中间件外层，才能记录 panic 后的最终状态。避免叠加 Gin 内置日志或恢复中间件。

## 选择范围

[完整示例](../assets/gin-service-template/) 提供用户查询和订单创建。根据用户目标选取源码，保留所需的隐藏文件。不要复制本机配置、凭据、构建产物或临时文件。

| 需要的能力 | 取舍与检查 |
| --- | --- |
| 纯 HTTP | 保留进程入口、配置、日志、中间件、HTTP 生命周期和实际路由。移除不用的仓储和客户端装配，包括构造参数、导入、探针、配置和测试中的残留依赖 |
| 数据持久化 | 按目标数据库选择连接实现、Store 和迁移。示例使用 MySQL 8.4 与 GORM，其他数据库需重新核对 SQL 方言和锁语义 |
| gRPC | 保留契约、生成代码、注册与停机路径。仅用 HTTP 时同时移除 RPC 装配、配置和不再使用的生成目标 |
| 缓存或消息队列 | 只保留选中的客户端和实际使用方，同步调整配置、健康检查、关闭流程和本地 Compose 服务 |

只需要独立 gRPC 时，按[纯 gRPC 服务](grpc.md#纯-grpc-服务)选取文件。移除 MySQL 时同步移除 `internal/mysqltest`、数据库集成测试和初始化脚本，检查错误摘要是否还引用 MySQL 驱动。新项目移除旧版 002 归档时也移除对应的校验和与升级测试。

完整示例在运行时可关闭部分组件，但仍会编译对应的客户端。用户要求精简依赖时，检查 `go list -deps ./cmd/api` 和 `go.mod`。未要求示例业务时，移除用户、订单及其专属测试和本地数据，沿一个实际用例验证装配。已有项目遵守[迁移规则](migrations.md)，不要改写已应用的迁移。

## 修改模块路径

1. 同步更新 `go.mod`、手写 Go 文件及测试的 import、`.golangci.yml` 中的 gci 前缀和文档示例。
2. 保留 gRPC 时更新 `.proto` 的 `go_package`，按[生成说明](../assets/gin-service-template/README.md#grpc-用户查询)执行 `make proto`。不要全文替换生成的 `*.pb.go`，这可能破坏序列化描述符中的长度信息，即使编译通过也可能读到错误的包路径。
3. 检查旧模块名 `example.com/gin-layout` 的残留。核对生成契约中的 Go 包选项与源文件一致，确认独立项目的 README 链接不再依赖 Skill 目录。

## 验收

- 通过实际路由引擎验证请求 ID 生成和透传、访问日志关联和健康检查跳过。仅在测试中挂载 panic 路由，检查通用 500 响应、一次恢复日志和一条状态为 500 的访问日志。
- 使用 `go mod tidy` 整理依赖并检查差异。格式化修改的 Go 文件，执行 `go build ./...`、`go test ./...`、`go vet ./...` 和模板的 `make lint`。改动并发或资源生命周期时，在支持的平台补跑 `go test -race ./...`。
- 使用隔离的测试资源启动服务，等待就绪后验证一个真实请求和相应结果。保留订单示例时，参照 [MySQL 集成测试](../assets/gin-service-template/README.md#mysql-集成测试)启用集成测试。没有提供测试实例时说明跳过情况。
- README 写明启动、配置、探针、主要请求和验证方式。只声明已交付的能力，模板本身未包含 pytest 套件。
