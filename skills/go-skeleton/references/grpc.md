# gRPC 接入

独立运行见 [cmd/grpc](../assets/gin-service-template/cmd/grpc/main.go)。在模板根目录运行 `go test -race ./cmd/grpc` 和 `go run ./cmd/grpc`。它与双协议入口复用 [RPC 处理器](../assets/gin-service-template/internal/server/grpc/handler/user/profile.go)、[用户查询用例](../assets/gin-service-template/internal/service/user/profile.go)、日志和一元拦截器，通过 `Reader` 注入[只读内存数据](../assets/gin-service-template/internal/store/memory/user.go)。对应的 TCP 测试验证正常响应、错误码、取消传播和停机。

## 纯 gRPC 服务

只有一个服务时可以用 `cmd/api/main.go`。入口只装配依赖和管理进程，依赖变多后将装配和停机移到独立的应用包。复用模板时只选取 RPC 契约、服务注册、拦截器和实际用例。去除 Gin、HTTP 路由、中间件及 HTTP 监听配置，独立校验 RPC 地址。共享 `pkg/logger`，通过拦截器记录访问和恢复 panic。

仅复现独立示例时，保留模块文件和以下路径中的源码、契约及测试。

- `cmd/grpc`、`pkg/grpc/user/v1`、`internal/server/grpc/handler/user`、`internal/server/grpc/interceptor`。
- `internal/model/user.go`、`internal/service/user`、`internal/store/memory`。
- `pkg/logger` 包本身和 `pkg/logger/handler`。跳过 Gin 专用的 `pkg/logger/adapter`，避免 `go mod tidy` 为未使用的适配器保留 Gin。

执行 `go mod tidy`、`go test -race ./...` 和[入口依赖检查](acceptance.md)。只检查二进制依赖时，其他未被入口导入的包仍可能让模块保留多余依赖。

用生成客户端验证正常响应、错误码和取消传播，检查停机时先停止接收请求，限时等待在途 RPC，超时强制停止。需要探针时可注册 gRPC Health 服务。

## 双协议服务

同时提供 HTTP 和 gRPC 时，默认在同一进程内使用不同监听端口。`internal/server/http.go` 和 `internal/server/grpc.go` 分别创建、监听和关闭各自的服务。`app` 先装配共享依赖并绑定所有启用的监听器，再启动服务。退出时两端共用停机时限，随后由 `app` 释放共享数据库连接。

```text
project/
├── pkg/grpc/user/v1/             # Proto 契约与生成的 Go 代码
└── internal/
    └── server/
        ├── http.go                     # HTTP 服务的创建、监听和停机
        ├── grpc.go                     # gRPC 服务的创建、监听和停机
        └── grpc/
            ├── handler/user/profile.go # 用户资料 RPC 的注册与协议适配
            └── interceptor/         # 一元 RPC 访问日志和 panic 恢复
```

- RPC 的 `.proto` 与生成的 `*.pb.go`、`*_grpc.pb.go` 一起放在 `pkg/grpc/<PKG_NAME>/`。需要版本化时，在包目录下保留 `v1/` 等版本目录，本例为 `pkg/grpc/user/v1/`。
- 由提供 RPC 的服务统一维护这份服务契约并提交生成代码。`go_package` 使用契约目录的完整 Go 导入路径。调用方通过版本化的 Go 模块依赖导入生成的客户端和消息类型，无需各自复制 `.proto` 或重新生成。
- RPC 方法按业务放在 `internal/server/grpc/handler/<module>/`，负责转换 Protobuf 请求与响应，并将业务错误映射为 gRPC 状态码。`internal/server/grpc.go` 创建服务时调用生成的注册函数，注入处理器和依赖。公开契约包承载 Protobuf 定义和生成代码，服务端依赖该包。

gRPC 服务端拦截器放在 `internal/server/grpc/interceptor/`，由 `internal/server/grpc.go` 注册。一元 RPC 访问日志记录完整方法名、gRPC 状态码与耗时。HTTP 中间件和 gRPC 拦截器通过 `ServiceContext.Logger` 复用结构化日志器，各自在协议边界读取请求信息。两个入口都需要请求 ID 时，可复用其生成与校验逻辑，由各自入口读写 HTTP header 或 gRPC metadata。

Gin Handler 和 gRPC 方法分别处理协议输入、输出及错误映射。两者从同一个 `ServiceContext` 获取用户仓储，传给共享用例，并向下传递各自的请求上下文。gRPC 状态码在协议边界映射。示例启用本地监听 `127.0.0.1:9090`，省略 `grpc.addr` 可只运行 HTTP。

访问日志拦截器放在 Recovery 外层，确保记录恢复后的状态码。调用和生成方法见 [README](../assets/gin-service-template/README.md#grpc-用户查询)。修改契约时同步检查 `go_package`、生成代码和客户端导入路径。
