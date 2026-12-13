package ginmiddleware

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"runtime/debug"
	"syscall"

	"github.com/gin-gonic/gin"
)

// Recovery 只在尚未提交响应时写入 JSON 500。日志不格式化 panic 的值。
func Recovery(logger *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			recovered := recover()
			if recovered == nil {
				return
			}
			// 让 net/http 中止连接，避免把传输中断当作一次正常的 200。
			if err, ok := recovered.(error); ok && (errors.Is(err, http.ErrAbortHandler) ||
				errors.Is(err, syscall.EPIPE) || errors.Is(err, syscall.ECONNRESET)) {
				panic(http.ErrAbortHandler)
			}

			written := c.Writer.Written()
			status := http.StatusInternalServerError
			if written {
				status = c.Writer.Status()
			}
			attrs := requestAttrs(c, status)
			attrs = append(attrs, "error", "panic", "panic_type", fmt.Sprintf("%T", recovered),
				"response_written", written, "stack", string(debug.Stack()))
			logger.ErrorContext(c.Request.Context(), "panic recovered", attrs...)

			if written {
				// 正常返回会让 net/http 将残缺的响应标记为传输完成。
				c.Abort()
				panic(http.ErrAbortHandler)
			}
			c.Header("Content-Length", "")
			c.Header("Content-Type", "")
			c.AbortWithStatusJSON(status, gin.H{"error": "internal server error"})
		}()
		c.Next()
	}
}
