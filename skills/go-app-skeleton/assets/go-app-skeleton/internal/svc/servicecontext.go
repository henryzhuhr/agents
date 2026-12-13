package svc

import (
	"context"
	"log/slog"

	"example.com/gin-layout/internal/service/user"
)

// ServiceContext 只存放进程级依赖。请求上下文由协议入口传给用例。
type ServiceContext struct {
	Logger *slog.Logger
	Users  user.Reader
	Health func(context.Context) error // 没有外部依赖时可省略。
}
