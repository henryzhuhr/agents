# 应用装配

以下为单 HTTP 服务示例。多服务以[应用私有边界](monorepo.md)为准，配置和日志在 app/<服务> 内加载，根目录 cmd 不可导入其 internal。CLI 和 Worker 见[可执行程序](commands.md)。

```text
project/
├── cmd/
│   └── api/
│       └── main.go             # 进程入口
├── internal/
│   ├── app/
│   │   └── api.go              # 初始化基础设施、启动和资源清理
│   ├── svc/
│   │   └── servicecontext.go   # 装配 Service 共享依赖
│   └── config/
│       └── config.go           # 配置加载、默认值与校验
└── configs/
    └── config.example.yaml     # 使用配置文件时提供脱敏示例
```

`app` 和 `router` 的文件按进程或用途命名，不重复包名：API 进程使用 `app/api.go`、`server/http/router/api.go`；增加 worker 等入口时可加 `app/worker.go`。

避免全局数据库句柄、全局 Service 和在 `init()` 中建立外部连接。只为实际消费的行为定义接口。配置示例需脱敏，真实凭据由部署环境注入。

## ServiceContext 的传递

- `cmd` 加载并校验配置文件，用配置的日志级别创建共享日志器；`app` 接收已验证的 `config.Config`，初始化基础设施并调用 `svc.NewServiceContext(...)`，整个应用实例共享同一个 `*svc.ServiceContext`。连接的创建与关闭由 `app` 负责。
- `NewServiceContext` 使用已有连接构造仓储，将仓储接口汇集到 `Store`。`app` 将日志器、运行配置、数据库连接和健康检查函数传给 `NewServiceContext`。Handler 和 Service 使用共享日志器和配置，探针调用 `ServiceContext.Health`。记录请求日志时使用当前请求的上下文。登录限流等独立能力单独注入。Service 只读取自己负责的配置段。
- `app` 将 `svcCtx` 显式传给服务构造函数，HTTP 服务再调用 `router.New(svcCtx)`。注册路由时，Handler 构造函数接收该指针并返回持有它的 `gin.HandlerFunc`。
- 每次请求到来时，Handler 调用对应业务用例的构造函数，例如 `userservice.NewProfileService(c.Request.Context(), svcCtx.Store.User)`，创建当前请求的 Service。Service 使用请求上下文传递超时与取消。需要跨入口复用的用例按实际能力收窄参数，避免纯 gRPC 或 CLI 通过完整 `ServiceContext` 引入数据库客户端。共享依赖在启动时装配，请求状态留在各自的请求中。

## 配置与依赖注入

配置是启动时装配的只读数据，不是需要替换的行为依赖。默认把完整的 `config.Config` 放入 `svcCtx.Config`，由 Service 按需读取。

- **值为准**：配置以值传递，启动后视为只读；Service 只读取自己负责的配置段，不修改配置，也不把配置到处转发。
- **不包汇总类型**：不要建立包含所有业务配置的 `BusinessConfig`，它只是把同一个问题换个名字；需要分组时直接按模块拆 `OrderConfig`、`PaymentConfig` 等，再由 `Config` 组合。
- **接口只用于行为**：Store、缓存、消息发布器、限流器和外部客户端值得用接口或构造注入；配置字段不要逐项定义接口或 getter。
- **隔离按需升级**：模块配置明显增多、需要独立部署或形成安全边界时，再把子配置显式传入构造函数；模块较少时，从 `svcCtx.Config.<模块>` 读取即可。
