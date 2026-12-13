// Package interceptor 提供 gRPC 服务端拦截器。
package interceptor

import (
	"context"
	"log/slog"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/status"
)

// AccessLog 记录一元 RPC 的方法、状态码和耗时。
func AccessLog(logger *slog.Logger) grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		start := time.Now()
		resp, err := handler(ctx, req)
		rpcStatus, ok := status.FromError(err)
		if !ok {
			rpcStatus = status.FromContextError(err)
		}
		logger.InfoContext(ctx, "grpc request",
			"method", info.FullMethod,
			"code", rpcStatus.Code().String(),
			"latency_ms", time.Since(start).Milliseconds(),
		)
		return resp, err
	}
}
