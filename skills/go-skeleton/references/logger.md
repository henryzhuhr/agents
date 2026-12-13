# 公共日志实现

业务和基础设施接收 `*slog.Logger`。由入口创建日志器并负责刷新。公共库实现标准 `slog.Handler`，当前后端为 zap。

## 接入

- 取 `pkg/logger` 包的 Go 文件和 `pkg/logger/handler/`。只有接入 Gin 框架诊断时才带 `pkg/logger/adapter/`。HTTP 中间件见 [Gin 日志](gin-logging.md)。
- `logger.New(logger.Config{})` 返回日志器、清理函数和错误。默认输出 JSON 到 stderr，等级为 Info。需要替换默认日志器时由入口显式调用 `slog.SetDefault`。
- 启动失败和正常退出都要检查清理错误。所有日志生产者停止后再清理，避免 `os.Exit` 跳过 defer。见[可运行示例](../assets/gin-service-template/pkg/logger/README.md#初始化与清理)。

## 按需配置

| 需求 | 查看 |
| --- | --- |
| 文件、控制台、调用位置和堆栈 | [输出配置](../assets/gin-service-template/pkg/logger/README.md#配置) |
| 在线调整等级、控制重复日志 | [动态等级与采样](../assets/gin-service-template/pkg/logger/README.md#动态等级与采样) |
| 分组、请求 ID、TraceID 和 SpanID | [字段与 Context](../assets/gin-service-template/pkg/logger/README.md#字段分组与-context) |
| 新增后端或处理写入失败 | [扩展与错误处理](../assets/gin-service-template/pkg/logger/README.md#扩展与错误处理) |
