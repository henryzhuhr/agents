# Gin 接入

Gin 是日志体系的接入方。`adapter.NewGin(log)` 返回独立适配器，构造时不修改 Gin。入口在 `gin.New()` 之前显式将适配器的 `DebugPrint`、`DebugPrintRoute`、`Writer()` 和 `ErrorWriter()` 绑定到 Gin 的 `DebugPrintFunc`、`DebugPrintRouteFunc`、`DefaultWriter` 和 `DefaultErrorWriter`，将框架输出交给同一个 slog Handler，并标注 `component: gin`。路由注册等诊断使用 Debug，框架 `[WARNING]` 使用 Warn，错误 writer 使用 Error。Gin 的 debug/release 模式仍控制其内部调试输出；日志等级过滤继续生效。

这些 Gin 钩子是进程全局变量，Gin 没有按 Engine 设置它们的 API；需要接入时由入口负责赋值，只能在初始化阶段设置，不在创建每个引擎或处理请求时重设。框架文本经过适配器转发时，source 可能指向适配位置；直接使用 slog 的业务日志仍保留原始调用位置。

公共中间件位于 `pkg/middleware/gin`（包名 `ginmiddleware`），通过标准 slog API 和 `pkg/logger` 的 Context 字段接入日志，不导入应用的 `internal` 包。

```go
r := gin.New()
r.Use(
    ginmiddleware.RequestID(),
    ginmiddleware.AccessLog(log),
    ginmiddleware.Recovery(log),
)
```

RequestID 在最外层关联 HTTP 访问和错误日志。AccessLog 位于 Recovery 外层，panic 被处理后仍记录一次状态为 500 的访问日志。模板访问日志统一使用 Info；预期 401/404 不提升为 Warn，panic 由 Recovery 单独记录一次 Error 和堆栈，并返回通用 JSON 500。不要再叠加 `gin.Logger()` 或 `gin.Recovery()`，避免重复输出。服务专属的鉴权等中间件仍放在 `internal/server/http/middleware`。

## 请求关联

- 每个 HTTP 请求必须有 `X-Request-ID`，由 `pkg/middleware/gin/requestid.go` 处理。
- 合法入站 ID（`[A-Za-z0-9._-]{1,64}`）透传；缺失或非法时生成新的十六进制 ID。
- RequestID 写入响应头、`gin.Context` 和标准请求上下文。Service、Store 和数据库调用沿用 `c.Request.Context()` 派生的上下文，使用 `WarnContext` 等方法自动关联请求。
- 入口可通过 `middleware.RequestIDFromGin(c)` 显式传入 ID，兼容未配置提取器的 slog Handler。模板的 zap Handler 只输出一次同名同值的根级 ID。不要在共享 Logger 上绑定请求数据。
- 用户报告问题时，以响应头的 ID 搜索日志。

## 验证清单

- 400 和 404 不产生 `Error` 日志，但会出现在访问日志。
- 500 日志包含 `request_id`、method、path、status 和脱敏的 `error` 摘要；panic 500 由 Recovery 中间件记录。
- 响应头带 `X-Request-ID`，合法入站值被原样透传。
- 健康检查端点不出现在访问日志中。
- 日志中没有请求体、令牌等敏感信息。
- `log_level: debug` 仅在需要时开启，开启后可看到额外 4xx 排查日志（如果代码中已添加）。
- 构建与静态检查通过：`gofmt -l .`、`go build ./...`、`go vet ./...`。
