# 项目目录规划

## 顶层目录

```text
project/
├── cmd/              # 按需设置 cmd/api、cmd/worker 等入口，小工具可直接用 main.go
├── internal/         # 应用装配、业务代码和基础设施
│   ├── app/          # 启动与资源生命周期
│   ├── svc/          # 按需：入口共享的依赖
│   ├── config/       # 配置加载与校验
│   ├── server/       # HTTP 与可选 gRPC 的生命周期和协议入口
│   ├── service/      # 业务用例与规则
│   ├── store/        # 按需：存储访问实现
│   ├── model/        # 业务模型（实体与值对象）
│   └── infra/        # 按需：外部连接、限流等基础能力
├── pkg/              # 按需：可复用的日志库、中间件或公开契约
├── configs/          # 按需：使用配置文件时放脱敏示例
├── api/              # 按需：OpenAPI 等接口契约
├── migrations/       # 按需：数据库迁移
├── tests/e2e/        # 按需：pytest 端到端接口测试
├── scripts/          # 按需：开发与构建脚本
├── deployments/      # 按需：部署配置
├── go.mod
├── go.sum            # 由 Go 工具按实际依赖生成
├── .golangci.yml     # 必须：golangci-lint v2 检查配置
└── README.md         # 启动、配置、请求与验证说明
```

需要细化目录时，按任务选择[启动与依赖注入](assembly.md)、[HTTP 接入](http.md)或[模块划分](modules.md)。

## 设计依据

目录名称和分层方式是本模板的项目约定。

| 目录或设计 | 依据与约束 |
| --- | --- |
| `cmd/` | Go 官方模块布局指南介绍的可执行程序目录惯例，并非编译器要求 |
| `internal/` | Go 工具链支持的包导入访问限制，适合应用内部代码 |
| `pkg/` | 部分社区项目采用的可选目录；无对外复用需求时不创建，也不会自动使包成为公共 API |
| `internal/server/http/{handler,router}/` 与 `pkg/middleware/gin/` | 对 HTTP 处理、路由注册和 Gin 中间件职责的组织选择，目录名称由项目决定 |
| `service/`、`store/` | 分层架构与仓储模式的应用，帮助分离业务规则和存储实现 |
| `migrations/` | 数据库迁移文件的组织选择，按项目迁移工具约定使用 |

依赖隔离借鉴 Clean Architecture 的思想，但仅有 `handler → service → store` 的目录或调用链并不等于完整实现整洁架构；应检查实际源码依赖和业务边界。`infra`、`dto` 等名称同样是本模板的组织约定，不应描述为 Go 社区统一标准。

- [Go 官方模块布局指南](https://go.dev/doc/modules/layout)：理解 `cmd`、`internal` 与服务器项目布局；本技能的分层名称属于项目约定。
- [Gin 官方文档](https://gin-gonic.com/en/docs/)：实现路由、中间件与绑定时，按项目使用版本核对具体 API。
- [golang-standards/project-layout](https://github.com/golang-standards/project-layout)：社区项目布局参考，非 Go 官方标准；按需参考，不将其目录列表视为必建清单。
