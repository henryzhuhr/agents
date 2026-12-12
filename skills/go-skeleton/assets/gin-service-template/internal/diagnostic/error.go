// Package diagnostic 提供应用日志允许记录的错误摘要。
package diagnostic

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/go-sql-driver/mysql"
)

// Summary 不拼接驱动错误原文、SQL 或请求数据。调用方继续用原始错误做判断。
func Summary(err error) string {
	var dbErr *mysql.MySQLError
	var netErr net.Error
	switch {
	case errors.Is(err, context.Canceled):
		return "context canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "deadline exceeded"
	case errors.As(err, &dbErr):
		return fmt.Sprintf("mysql error %d", dbErr.Number)
	case errors.As(err, &netErr):
		if netErr.Timeout() {
			return "network timeout"
		}
		return "network error"
	default:
		return "internal error"
	}
}

// Wrap 用固定的操作名称包装可能包含连接参数的底层错误。
// Error 只暴露允许记录的摘要，errors.Is/As 仍能检查原始原因。
func Wrap(operation string, cause error) error {
	return &operationError{operation: operation, cause: cause}
}

type operationError struct {
	operation string
	cause     error
}

func (e *operationError) Error() string { return e.operation + ": " + Summary(e.cause) }
func (e *operationError) Unwrap() error { return e.cause }
