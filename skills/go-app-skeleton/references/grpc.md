# gRPC 接入

先按需求选择空服务或用户查询示例。独立和双协议的用户查询示例共用[服务构造与停机](../assets/go-app-skeleton/internal/server/grpc/server.go)、[一元拦截器](../assets/go-app-skeleton/internal/server/grpc/interceptor/)和[用户查询](examples.md#用户查询)。

## 纯 gRPC 服务

### 只提供健康检查

模板的 `grpcserver.New` 会注册用户查询。空服务在入口直接创建 `grpc.Server`，复用公共日志库（省去 Gin 的 `adapter/`）和一元拦截器。使用 gRPC 自带的 `health` 和 `health/grpc_health_v1`（别名 `healthpb`），无需用户协议、模型、仓储或自定义 proto。

```go
rpc := grpc.NewServer(
    grpc.ConnectionTimeout(2*time.Second),
    grpc.ChainUnaryInterceptor(interceptor.AccessLog(log), interceptor.Recovery(log)),
)
probe := health.NewServer()
healthpb.RegisterHealthServer(rpc, probe)
```

用空服务名调用 `Health.Check`，确认返回 `SERVING`。停机时先调用 `probe.Shutdown()`，再限时执行 `rpc.GracefulStop()`，超时调用 `rpc.Stop()`。按[入口检查](acceptance.md)确认未带入用户示例。

### 内存用户查询

从 [cmd/grpc](../assets/go-app-skeleton/cmd/grpc/main.go) 启动，直接注入 Reader 和 logger。独立入口按 `-addr`、`GRPC_ADDR`、`127.0.0.1:9090` 的顺序选择监听地址，无需配置文件。

首次从模板初始化时，在模板根目录运行 `go mod tidy` 生成 `go.sum`。然后用 `go test -race ./cmd/grpc ./internal/server/grpc/...` 验证，无需 HTTP 和数据库。

单独提取该示例时只需以下模块内文件及对应测试，之后运行 `go mod tidy`。

- `go.mod`、`cmd/grpc/` 和 `pkg/grpc/user/v1/`。
- `internal/server/grpc/` 整个子树、`internal/diagnostic/`、`internal/service/user/`、`internal/model/user.go` 和 `internal/store/memory/`。
- `pkg/logger` 包的 Go 文件与 `pkg/logger/handler/`。省去 Gin 专属的 `adapter/`。

按[入口检查](acceptance.md)排除未选择的客户端，同时核对 go.mod。维护协议时保留 [生成入口和工具模块](code-generation.md)，可用 `go generate ./...` 重建。

## 双协议服务

在 `cmd/api` 选定的 YAML 中启用 `grpc.addr`，独立入口的 `-addr` 和 `GRPC_ADDR` 不参与配置。HTTP 和 RPC 使用不同端口，注入同一用户读取实现。启动前绑定两个地址，任一失败都释放已绑定端口和资源。停机时同时排空，随后关闭共享资源。详见[应用装配](assembly.md)。

## 契约与验证

- 契约和生成文件按版本放入 `pkg/grpc/<服务>/v1/`。提供方维护 proto，调用方通过发布的模块依赖使用生成客户端。换 module 时更新 `go_package`，按[生成步骤](code-generation.md)重建。
- RPC Handler 转换消息和状态码，向用例传递原请求 Context。取消、超时和内部错误只返回安全文案。AccessLog 在 Recovery 外层，记录最终状态。panic 只记录类型和堆栈，不记录原文。
- 通过真实 TCP 验证请求和停机。用户查询另测非法参数、未找到和取消传播。建连时限要短于停机窗口，需要覆盖客户端已连接但未完成 HTTP/2 握手的情况。
