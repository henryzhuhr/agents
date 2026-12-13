package ginmiddleware

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
)

var skippedHealthPaths = map[string]struct{}{
	"/healthz":  {},
	"/livez":    {},
	"/readyz":   {},
	"/startupz": {},
}

// AccessLog 使用 slog 记录 HTTP 访问日志，不记录 query，也跳过健康检查端点。
// 在 Recovery 之前注册，以便记录恢复后的状态或已中断的响应。
func AccessLog(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		completed := false
		defer func() {
			// 写入前中止时没有实际状态码，不能记录 Gin 默认的 200。
			if !completed && !c.Writer.Written() {
				return
			}
			if _, skip := skippedHealthPaths[c.FullPath()]; skip {
				return
			}
			attrs := requestAttrs(c, c.Writer.Status())
			attrs = append(attrs, "latency_ms", time.Since(start).Milliseconds())
			if !completed {
				attrs = append(attrs, "aborted", true)
			}
			logger.InfoContext(c.Request.Context(), "http request", attrs...)
		}()

		c.Next()
		completed = true
	}
}

func requestAttrs(c *gin.Context, status int) []any {
	path := c.FullPath()
	if path == "" {
		// 未匹配的路径可能包含敏感信息，访问和恢复日志都只记录固定标记。
		path = "<unmatched>"
	}
	attrs := []any{
		"method", c.Request.Method,
		"path", path,
		"status", status,
	}
	if id := RequestIDFromGin(c); id != "" {
		attrs = append(attrs, "request_id", id)
	}
	return attrs
}
