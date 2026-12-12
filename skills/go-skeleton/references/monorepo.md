# 单仓库多服务

拆分订单、用户等有数据关联的模块前，先核对[服务间依赖和数据所有权](service-boundaries.md)。多服务的入口和配置路径优先采用本文约定。

同仓库多个服务分别启动、构建和部署时，默认共用根目录一个 Go module。一个进程内的多个业务模块按[模块边界](modules.md)组织。仅增加 gRPC 监听端口无需拆服务。

## 目录

认证和鉴权合在 auth，订单独立为 order。配置、迁移和部署文件统一在根目录按服务归类，按需创建。

```text
project/
├── cmd/
│   ├── auth/main.go
│   └── order/main.go
├── app/
│   ├── auth/
│   │   ├── auth.go                 # auth.Run(ctx)
│   │   └── internal/
│   │       ├── config/
│   │       ├── svc/
│   │       ├── server/
│   │       ├── service/
│   │       │   ├── authentication/
│   │       │   └── authorization/
│   │       ├── store/
│   │       └── model/
│   └── order/
│       ├── order.go                # order.Run(ctx)
│       └── internal/               # 同样分层，持有订单业务
├── internal/infra/                 # 仓库内共享的资源构造和生命周期工具
├── pkg/
│   ├── logger/
│   ├── middleware/gin/
│   └── grpc/                       # 按需提供版本化契约
├── configs/{auth,order}/
├── migrations/{auth,order}/
├── deployments/{auth,order}/
├── tests/e2e/
├── Makefile
├── go.mod
└── go.sum
```

## 从单服务模板装配

- 按[初始化与裁剪](scaffolding.md)选取组件。将进程信号和退出码处理放在 `cmd/<服务>/main.go`，调用同名应用包的 `Run(ctx context.Context) error`。每个 main 只启动自己的服务。
- 把配置加载、日志初始化和模板 `internal/app` 的装配逻辑放在 `app/<服务>/<服务>.go`。该包负责监听、停机、启动失败清理和最后刷新日志。根目录入口和兄弟服务都不能导入 `app/<服务>/internal/...`。
- 将模板的 `internal/{config,svc,server,service,store,model}` 按需放到各自的 `app/<服务>/internal/`，同步调整 import 和测试中的迁移路径。每个进程独立持有配置、ServiceContext、监听器和连接池。迁移由对应服务的部署流程执行。
- 模板的 `internal/mysqltest` 引用了应用配置和订单表，只供相应服务的集成测试使用。按服务选择迁移与开发数据目录，避免对不同服务的 SQL 做全仓库排序。共享的错误摘要和日志代码不要依赖某个服务的私有类型。
- 根目录保留一份公共日志库和 Gin 中间件。各应用创建自己的日志器，使用 `log.With("service", name)` 后注入，启用 Gin 的服务分别注册 RequestID、AccessLog 和 Recovery。共享资源构造函数不依赖服务私有包。
- 服务间通过 HTTP 或 [gRPC 契约](grpc.md)交互，调用方在自己的应用内适配客户端。Go 允许导入兄弟服务的外层应用包，审查时仍需排除通过该包调用其他服务业务的情况。不要将私有 Store 或行模型移入共享包来绕过限制。

## 独立运行与验收

从仓库根目录启动。配置加载器读取 `CONFIG_FILE`，未提供时使用各自的 `configs/<服务>/config.yaml`。例如 auth 和 order 的 HTTP 分别监听 8080、8081。在两个终端分别执行以下命令。

```sh
CONFIG_FILE=configs/auth/config.yaml go run ./cmd/auth
CONFIG_FILE=configs/order/config.yaml go run ./cmd/order
```

根目录 Makefile 可提供对应的 `run-auth`、`run-order` 和独立构建目标。将单服务验收命令中的 `./cmd/api` 换为实际入口。

```sh
go build -o bin/auth ./cmd/auth
go build -o bin/order ./cmd/order
go test ./...
go list -deps ./cmd/auth
go list -deps ./cmd/order
```

检查各入口的依赖图不含兄弟服务的应用包。按实际协议分别验证两个服务的就绪状态、日志服务名和业务请求。单独停止一个进程，确认另一个仍在运行。跨服务请求按约定验证依赖不可用时的行为。
