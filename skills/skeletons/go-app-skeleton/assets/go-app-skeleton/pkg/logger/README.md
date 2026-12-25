# logger

以 `log/slog` 为公共日志 API，以 zap 为底层引擎。业务和基础设施接收 `*slog.Logger`，使用标准库的 `InfoContext`、`With`、`WithGroup` 等方法；后端扩展实现 `slog.Handler`。

```text
业务 / HTTP 中间件 / 框架适配器
              │
         slog.Logger
              │
     handler.ZapHandler
              │
       zapcore.Core.Check
              │
     stderr / stdout / 文件
```

## 目录与职责

| 文件 | 职责 |
| --- | --- |
| [config.go](config.go) | 输出、等级、采样、调用位置、堆栈及 Context 提取配置 |
| [logger.go](logger.go) | `New`、输出资源创建、刷新与关闭 |
| [context.go](context.go) | 注入和读取请求关联字段 |
| [handler/zap.go](handler/zap.go) | `slog.Handler` 的 zap 实现 |
| [handler/level.go](handler/level.go) | slog 到 zap 的等级映射 |
| [adapter/gin.go](adapter/gin.go) | Gin 框架调试及错误输出适配 |

## 初始化与清理

`New(Config)` 返回 `(*slog.Logger, func() error, error)`。下面是可直接运行的最小示例，导入路径应随项目模块名调整：

```go
package main

import (
    "context"
    "errors"
    "fmt"
    "log/slog"
    "os"

    "example.com/gin-layout/pkg/logger"
)

func main() {
    if err := run(); err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }
}

func run() (err error) {
    log, closeLogger, err := logger.New(logger.Config{
        Level:     slog.LevelInfo,
        AddSource: true,
    })
    if err != nil {
        return err
    }
    defer func() { err = errors.Join(err, closeLogger()) }()

    slog.SetDefault(log)
    log.InfoContext(context.Background(), "service started", "service", "api")
    return nil
}
```

`New` 不修改 `slog.Default()`。按需显式调用 `slog.SetDefault`，或通过构造函数注入返回的日志器。模板入口见 [cmd/api/main.go](../../cmd/api/main.go)。

清理应在 HTTP、RPC、后台任务和基础设施停止产生日志之后执行，启动失败时也要执行。不要在持有清理 defer 的函数中调用 `os.Exit`。清理函数只执行一次资源释放，重复调用返回同一个同步结果；关闭后不再使用日志器及其派生实例。

## 配置

| 字段 | 零值行为 | 说明 |
| --- | --- | --- |
| `Level` | Info | `slog.Leveler`；固定等级可传 `slog.LevelInfo`，动态等级传 `*slog.LevelVar` |
| `Encoding` | `json` | 支持 `json` 和 `console`，其他值返回错误 |
| `OutputPaths` | `[]string{"stderr"}` | 所有输出接收相同日志，支持 `stdout`、`stderr`、文件路径及已注册的 zap sink |
| `AddSource` | false | 从 `slog.Record.PC` 获取调用位置，JSON 中字段名为 `source` |
| `StacktraceLevel` | nil，关闭 | 达到指定 slog 等级时采集堆栈；独立于 `AddSource` |
| `Sampling` | nil，关闭 | 按等级和消息采样，见下方示例 |
| `ContextAttrs` | `logger.ContextAttrs` | 并发安全的 `func(context.Context) []slog.Attr`，提取根级关联字段 |

JSON 的基础字段为 `time`、`level`、`msg`，启用后增加 `source` 和 `stacktrace`。时间使用 RFC3339Nano 格式，Duration 字段输出为字符串。等级按 zap 编码为小写名称。

文件按追加方式打开，父目录需要预先存在；轮转由部署方管理。本库刷新并关闭自己打开的文件，不关闭 stdout/stderr，也不对标准流执行 fsync。所有输出共用编码和过滤策略，当前不提供按等级分流的配置。

这些是 Go 初始化配置；当前模板的 YAML 只通过 `log_level` 配置等级，其余选项在入口传入。

### 动态等级与采样

```go
var level slog.LevelVar
level.Set(slog.LevelInfo)

log, closeLogger, err := logger.New(logger.Config{
    Level: &level,
    Sampling: &logger.SamplingConfig{
        Interval:   time.Second,
        Initial:    100,
        Thereafter: 10,
    },
})
// 检查 err，并在退出时调用 closeLogger。
```

上述采样配置在每个时间窗口内，对同一 zap 等级和消息保留前 100 条，之后每 10 条保留一条；结构化字段不参与采样键。`Interval` 必须为正数，两个数量必须非负；`Thereafter: 0` 表示首批之后全部丢弃。

调用 `level.Set(slog.LevelDebug)` 会影响共享该 LevelVar 的所有派生日志器。采样通过 `Core.Check` 执行。自定义 slog 等级按 Debug、Info、Warn、Error 区间映射到 zap，高于 Error 的等级仍按 Error 输出，不触发 Panic/Fatal。

## 字段、分组与 Context

```go
requestLog := log.With("service", "api").WithGroup("request")
requestLog.InfoContext(ctx, "request completed", "method", "GET", "status", 200)
```

`service` 位于根级，`method` 和 `status` 位于 `request` 对象中。派生日志器不修改父实例，可并发使用。通过 `With` 绑定的 `slog.LogValuer` 在绑定时解析，逐条日志的值在处理时解析；输入的 Any 值和分组数据应视为只读。

请求入口可以注入已校验的链路字段：

```go
ctx = logger.WithContextAttrs(ctx,
    slog.String("trace_id", traceID),
    slog.String("span_id", spanID),
)
log.InfoContext(ctx, "load user profile", "user_id", userID)
```

默认提取器将字段放在根级，即使日志器调用了 `WithGroup`。它不会自动创建链路 ID，也不读取任意字符串 Context key。Gin 的 RequestID 中间件会把已校验的 ID 写入响应头、`gin.Context` 和 `c.Request.Context()`。Service、Store 传递当前请求上下文并使用 `InfoContext` 等方法即可关联请求。

自定义 `Config.ContextAttrs` 会替换默认提取器。若既要读取追踪库又要保留 `WithContextAttrs` 字段，需要在自定义函数中合并 `logger.ContextAttrs(ctx)`。该函数应可并发调用，不修改 Context 或共享字段，也不要依赖 Context 未取消；调用日志时保留当前请求 Context。

`WithContextAttrs` 重复绑定同名的非空关联字段时以新值为准，不修改父上下文。为兼容没有提取器的标准 slog Handler，协议入口也可显式传入相同的 ID。根级记录中已有同名同值的字符串时，zap Handler 跳过对应的 Context 字段。显式日志字段仍按原顺序追加。

使用稳定的字段名，避免与 `With` 字段和 `time`、`level`、`msg` 等保留字段重名。只记录排查所需的 ID、错误类别和错误码。不要记录密码、令牌、Cookie、请求体或完整 SQL 参数。

## Gin 接入

`NewGin(log)` 返回独立的适配器，不修改任何 Gin 全局变量。框架诊断钩子由 Gin 定义为进程全局变量，需要统一接入时，由应用入口在启动阶段显式绑定：

```go
ginLog := adapter.NewGin(log)
gin.DebugPrintFunc = ginLog.DebugPrint
gin.DebugPrintRouteFunc = ginLog.DebugPrintRoute
gin.DefaultWriter = ginLog.Writer()
gin.DefaultErrorWriter = ginLog.ErrorWriter()

r := gin.New()
r.Use(
    ginmiddleware.RequestID(),
    ginmiddleware.AccessLog(log),
    ginmiddleware.Recovery(log),
)
```

对应导入路径：

```go
"example.com/gin-layout/pkg/logger/adapter"
ginmiddleware "example.com/gin-layout/pkg/middleware/gin"
"github.com/gin-gonic/gin"
```

`NewGin` 只创建适配器，不安装中间件、不改变 Gin 模式，也不创建或关闭底层输出资源。它提供 `DebugPrint`、`DebugPrintRoute`、`Writer()` 和 `ErrorWriter()`；可创建多个实例，各自持有传入的日志器。只有上面显式赋值的操作会改变 Gin 全局状态，必须在创建引擎和启动 goroutine 之前完成，不能在运行中重设。框架日志附带 `component: gin`：路由注册等诊断使用 Debug，框架警告使用 Warn，错误 writer 使用 Error；Gin debug/release 模式和 slog 等级共同控制是否输出。

若不需要框架内部诊断，可以省略这些全局赋值，只注册按引擎生效的中间件。Gin 的框架诊断没有按 Engine 设置这些钩子的 API。

AccessLog 位于 Recovery 外层，使用 Info 记录实际状态，跳过健康检查，不记录 query。Recovery 单独记录一次 Error，包含异常类型、堆栈和 `response_written`，不格式化 panic 原文。不要叠加 `gin.Logger()`、`gin.Recovery()` 或使用 `gin.Default()`。

响应尚未写出时，Recovery 返回通用 JSON 500。已经写出时，状态码无法改写，Recovery 通过 `http.ErrAbortHandler` 中断传输，不追加 JSON。访问日志保留原状态并标记 `aborted=true`。流式客户端应检查响应体的读取错误。

直接调用 slog 时，Handler 保留 Record 中的原始调用位置。Gin 框架文本经过适配器或 writer 转发后，source 可能指向适配位置。

## 扩展与错误处理

业务层继续使用标准 slog API。替换引擎时实现 `slog.Handler` 并在入口装配；接入框架时在 `adapter` 添加适配器。当前没有 go-zero/logx 适配实现。

已有 zap Core 可通过 `handler.NewZap(core, handler.Options{...})` 接入，原有 Core 的过滤和采样继续生效。Core 由调用方持有并负责同步、关闭；`zap.AddCaller` 和 `zap.AddStacktrace` 属于 zap Logger 选项，直接使用 Core 时应改用 Handler 的 `AddSource` 和 `StacktraceLevel`。

创建失败由 `New` 返回错误；输出写入错误由 zap 默认写到 stderr（自定义 Core 已指定错误输出时沿用其设置），`Handle` 不将它们返回给 slog 调用方。文件同步错误通过 `closeLogger` 返回。不要将日志写入成功当作业务成功或审计持久化的保证。

## 验证

在模板根目录执行：

```bash
go test -race ./pkg/logger/... ./pkg/middleware/gin
```

现有测试覆盖 slog Handler 标准契约、字段与分组、LogValuer、调用位置、等级、采样、Context、文件生命周期及 Gin 接入行为。
