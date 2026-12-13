# HTTP 错误日志

在确定响应的边界记录错误。Service 和 Store 保留错误链交给调用方，避免多层重复告警。

| 场景 | 处理 |
| --- | --- |
| 2xx、预期 4xx | 保留访问日志。需要排查输入问题时才增加 Debug |
| 5xx | Handler 输出一次 Error，响应使用通用文案。参考[用户查询](../assets/gin-service-template/internal/server/http/handler/user/profile.go) |
| 健康检查 | 跳过访问日志。依赖故障记录一次 Error 并返回 503。参考[就绪探针](../assets/gin-service-template/internal/server/http/router/health.go) |
| panic | 由 [Recovery](gin-logging.md) 记录异常类型、堆栈和实际状态。未写出时返回 JSON 500，已写出时中断传输，不追加 JSON |

## 字段

- 使用稳定的事件名和 `request_id`、`method`、`path`、`status`、`error`。按需补充已验证的业务 ID。
- 使用路由模板，未匹配时写 `<unmatched>`。不记录请求体、查询字符串、Cookie、凭据或 SQL 参数。
- 用 `errors.Is/As` 区分已知原因。日志只写[错误摘要](../assets/gin-service-template/internal/diagnostic/error.go)，例如超时类别或驱动错误码。不要把底层错误原文拼接到消息中。
