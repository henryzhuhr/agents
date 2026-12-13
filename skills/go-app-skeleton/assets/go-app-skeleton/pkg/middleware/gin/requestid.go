// Package ginmiddleware 提供使用 slog 的 Gin HTTP 中间件。
package ginmiddleware

import (
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"regexp"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"

	"example.com/gin-layout/pkg/logger"
)

// RequestIDHeader 是请求和响应中传递请求 ID 的头部。
const RequestIDHeader = "X-Request-ID"

const requestIDKey = "request_id"

var validRequestID = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)

// RequestID 校验或生成请求 ID，写入响应头、Gin 和下游的标准请求上下文。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !validRequestID.MatchString(id) {
			id = newRequestID()
		}
		c.Set(requestIDKey, id)
		c.Header(RequestIDHeader, id)
		ctx := logger.WithContextAttrs(c.Request.Context(), slog.String(requestIDKey, id))
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

// RequestIDFromGin 返回当前请求的 ID；未启用中间件时返回空字符串。
func RequestIDFromGin(c *gin.Context) string {
	return c.GetString(requestIDKey)
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err == nil {
		return hex.EncodeToString(b[:])
	}
	// crypto/rand 失败时仍保证日志可关联，退化到时间戳。
	return strconv.FormatInt(time.Now().UnixNano(), 16)
}
