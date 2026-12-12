# HTTP 错误日志

## 何时记录

| HTTP 状态 | 是否记录 | 级别 | 位置 |
| --- | --- | --- | --- |
| 4xx | 不写结构化 `Error`；访问日志仍记录 | `Debug`（可选） | Handler |
| 5xx | 必须 | `Error` | Handler |
| 2xx | 不记录业务日志 | — | 访问日志 |

- Handler 负责把业务错误映射为 HTTP 状态，并在 5xx 时记录内部错误。
- Service 和 Store 返回错误，不打印日志；错误向上传递，由 Handler 决定是否记录。
- 不要对 400/404 使用 `Error`，否则告警会被用户输入错误淹没。
- 启动、监听、关闭等生命周期事件使用 `Info`；关闭数据库失败等使用 `Error`。

## 字段约定

| key | 类型 | 说明 |
| --- | --- | --- |
| `request_id` | string | 请求关联 ID |
| `method` | string | HTTP 方法 |
| `path` | string | `c.FullPath()`，不要使用含用户输入的原始 URL。未匹配路由统一记录 `<unmatched>` |
| `status` | int | HTTP 状态码 |
| `error` | string | 经过筛选的错误摘要，例如 MySQL 错误码或超时类别 |
| `<business_id>` | number/string | 如 `user_id`、`order_id`，按需记录 |

- message 使用稳定、简短的事件名，如 `create order`、`load user profile`，便于检索和聚合。
- 不要用 `fmt.Sprintf` 拼接日志正文；把变量放进 key/value。
- 不要记录 `c.Request.Body`、`Authorization`、Cookie、密码、完整 SQL 参数。
- 内部使用 `%w` 保留错误链，映射状态时使用 `errors.Is/As`。输出前调用[错误摘要](../assets/gin-service-template/internal/diagnostic/error.go)，避免驱动错误携带用户数据。

## Handler 示例

### 5xx（必须记录）

```go
default:
    svcCtx.Logger.ErrorContext(ctx, "create order",
        "request_id", middleware.RequestIDFromGin(c),
        "method", c.Request.Method,
        "path", c.FullPath(),
        "status", http.StatusInternalServerError,
        "error", diagnostic.Summary(err),
    )
    c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
```

### 4xx（不写结构化 `Error`）

```go
case errors.Is(err, orderservice.ErrInvalidOrder):
    c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order"})
```

确需排查时，可在 `c.JSON` 前补一条 `Debug`：

```go
svcCtx.Logger.DebugContext(ctx, "request rejected",
    "request_id", middleware.RequestIDFromGin(c),
    "method", c.Request.Method,
    "path", c.FullPath(),
    "status", http.StatusBadRequest,
    "error", diagnostic.Summary(err),
)
```

## 禁止事项

- 使用 `fmt.Println` 或 `log.Printf` 输出业务日志。
- 把 `Error` 用在 400/404/参数校验等预期错误。
- 打印完整请求体、响应体、凭据或令牌。
- 同一错误在多层重复记录，或记录后吞掉错误。
- 只记录 `error` 而没有 `request_id`、method、path 等定位字段。
- 对健康检查等高频端点记录逐请求 `Info` 日志。
