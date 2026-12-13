// Package diagnostic 提供应用日志允许记录的错误摘要。
package diagnostic

import (
	"context"
	"errors"
	"net"
	"syscall"
)

// Summary 不拼接驱动错误原文、SQL 或请求数据。调用方继续用原始错误做判断。
func Summary(err error) string {
	var op *operationError
	var netErr net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "context canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	case errors.As(err, &op):
		return op.summary
	case errors.Is(err, syscall.EADDRINUSE):
		return "address already in use"
	case errors.Is(err, syscall.EADDRNOTAVAIL):
		return "address not available"
	case errors.As(err, &netErr):
		if netErr.Timeout() {
			return "network timeout"
		}
		return "network error"
	default:
		return "internal error"
	}
}

// Wrap 只记录固定的操作名和经过筛选的摘要，保留原始错误供 errors.Is/As 判断。
func Wrap(operation, summary string, cause error) error {
	return &operationError{operation: operation, summary: summary, cause: cause}
}

type operationError struct {
	operation string
	summary   string
	cause     error
}

func (e *operationError) Error() string { return e.operation + ": " + e.summary }
func (e *operationError) Unwrap() error { return e.cause }
