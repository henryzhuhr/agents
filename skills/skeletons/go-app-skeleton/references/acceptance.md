# 多场景交付验收

选择用户要求的场景，在隔离目录验证实际交付物。以用户需求作为输入，保留每个项目实际的构建和测试结果。在目标 module 根目录用 sh 调用 [入口检查脚本](../scripts/check-entry.sh)，参数依次是 main 包和需要排除的导入路径前缀。脚本检查完整编译依赖、构建临时二进制并执行入口包测试。另运行 go test ./... 覆盖内部包。

| 场景 | 需验证的行为 |
| --- | --- |
| CLI | 管道输入，成功与非法参数退出码，输出和诊断分离 |
| Worker | 停止接收、任务取消、有限重试和资源回收 |
| 纯 gRPC | 本地 TCP 验证状态码、取消和未完成握手时的停机，排除 Gin 和未要求的客户端 |
| net/http REST | 用真实路由验证状态码，排除 Gin |
| Gin REST | 默认无外部连接。校验 RequestID、访问日志、响应写出前后的 panic 和在途请求排空 |
| 双协议 | 同一进程共用查询用例，任一端口占用时释放另一监听器 |
| auth + order | 分别构建运行，禁止导入兄弟应用和越权访问数据，验证单独停机 |
| API + Worker + CLI | 分别构建并检查依赖，工具不因复用业务逻辑而编译服务端框架 |

Gin 的 [AccessLog](../assets/go-app-skeleton/pkg/middleware/gin/access_log.go) 默认跳过已注册的 `/healthz`、`/livez`、`/readyz` 和 `/startupz`。只有探针的服务可请求一个未注册路径，确认响应为 404，访问日志的 `path` 为 `<unmatched>`，且 `request_id` 与响应头 `X-Request-ID` 一致。

例如将 CHECK 设为脚本的绝对路径后，按实际入口选择命令。

```sh
sh "$CHECK" ./cmd/grpc github.com/gin-gonic/gin gorm.io github.com/redis github.com/go-sql-driver github.com/twmb github.com/rabbitmq
sh "$CHECK" ./cmd/order "$(go list -m)/app/auth"
```

按实际客户端的包前缀排除依赖。例如仅保留 Gin 时检查 `google.golang.org/grpc` 和 `go.mongodb.org/mongo-driver/v2/mongo`。Gin 的绑定器可能用到 Protobuf 或 BSON，不能据此判断项目引入了 gRPC 或 MongoDB 客户端。

脚本分别报告构建和入口测试。没有测试或全部跳过时显示 `SKIP tests`，保留成功的构建结果。依赖越界、构建失败或测试失败时退出码非零。测试数量包括子测试。构建通过只证明当前平台和构建标签下的依赖可用。没有实际运行的场景单独标明。

修改脚本后运行 `sh scripts/check-entry_test.sh`（在 Skill 根目录），覆盖无测试、全跳过、成功、失败和禁用依赖。
