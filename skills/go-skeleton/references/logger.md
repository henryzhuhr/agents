# 公共日志实现

业务代码使用 `log/slog`，公共实现放在模板的 `pkg/logger/`：

```text
pkg/logger/
├── config.go         # 输出、等级、采样、调用位置及堆栈策略
├── logger.go         # New、sink 创建、刷新与关闭
├── context.go        # 请求关联字段，供追踪/传输适配器注入
├── handler/
│   ├── zap.go        # slog.Handler 的 zapcore.Core 实现
│   └── level.go      # slog 到 zap 的等级映射
└── adapter/gin.go    # Gin 调试输出与错误输出接入 slog
```

`logger.New` 返回 `(*slog.Logger, closeLogger func() error, error)`，不修改全局日志器。零配置输出 JSON 到 stderr，等级为 Info，不记录调用位置和堆栈；模板入口启用调用位置，并保持 YAML `log_level` 配置。业务仍接收 `*slog.Logger`，无需导入 zap。

```go
var level slog.LevelVar
level.Set(slog.LevelInfo)
stackLevel := slog.LevelError
log, closeLogger, err := logger.New(logger.Config{
    Level: &level,
    AddSource: true,
    StacktraceLevel: &stackLevel,
    OutputPaths: []string{"stderr"},
})
if err != nil {
    return err
}
defer closeLogger() // 生产入口应检查刷新错误；所有日志生产者停止后调用
slog.SetDefault(log)
ctx = logger.WithContextAttrs(ctx,
    slog.String("trace_id", traceID),
    slog.String("span_id", spanID),
)
log.InfoContext(ctx, "request accepted", "user_id", userID)
level.Set(slog.LevelDebug) // 已派生的日志器共用动态等级
```

`Encoding` 支持 `json`（默认）和 `console`；`OutputPaths` 支持 stdout、stderr、文件路径和 zap 注册的 sink。文件由本库打开并在清理时关闭，轮转由部署方管理；stdout/stderr 由进程持有且不执行 fsync。清理函数可重复调用。

`Sampling` 默认为 nil（关闭）。启用时指定正数 `Interval`、非负的 `Initial` 和 `Thereafter`，对同一等级和消息按 zap 规则采样；`Thereafter: 0` 表示首批之后全部丢弃。处理器调用 `Core.Check`，不会绕过采样。动态等级在 Handler 中检查，直接使用自定义 Core 时它的过滤规则也继续生效。

`WithAttrs` 在绑定时解析 `LogValuer`，`WithGroup` 与逐条日志属性保持 slog 分组语义，派生日志器不修改父实例。`AddSource` 从 `Record.PC` 读取原始调用位置；通过标准库以外的框架转发日志时，适配器需要负责原始 PC。自定义 slog 等级映射到 Debug/Info/Warn/Error 区间，高于 Error 的等级仍按 Error 处理，不触发 zap 的 Panic/Fatal。

`StacktraceLevel` 默认 nil（关闭），启用后由 Handler 单独采集；直接使用 Core 不会继承 `zap.AddStacktrace`。`ContextAttrs` 默认读取 `WithContextAttrs` 注入的字段，也可注入并发安全的提取函数对接追踪库；提取的字段位于根级，不读取任意字符串 Context key，也不会自动生成链路 ID。输入字段与绑定的 Any 值应视为只读，避免并发修改。

Handler 的 `Handle` 经 `CheckedEntry.Write` 输出，sink 写入错误由 zap 默认写到 stderr（自定义 Core 已指定错误输出时沿用其设置）；文件同步错误从清理函数返回。当前模板没有 go-zero，不引入 `logx`；使用该框架时再在 `pkg/logger/adapter` 添加接入 slog 的适配器。

仅需接入 HTTP 时查看 [Gin 日志接入](gin-logging.md)。
