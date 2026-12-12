package server

import (
	"context"
	"errors"
	"fmt"
	"net"

	"google.golang.org/grpc"

	"example.com/gin-layout/internal/diagnostic"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	"example.com/gin-layout/internal/server/grpc/interceptor"
	"example.com/gin-layout/internal/svc"
	userv1 "example.com/gin-layout/pkg/grpc/user/v1"
)

type GRPC struct {
	addr   string
	server *grpc.Server
}

func NewGRPC(addr string, svcCtx *svc.ServiceContext) *GRPC {
	rpc := grpc.NewServer(grpc.ChainUnaryInterceptor(
		interceptor.AccessLog(svcCtx.Logger),
		interceptor.Recovery(svcCtx.Logger),
	))
	userv1.RegisterUserServiceServer(rpc, &userhandler.Server{
		Users: svcCtx.Store.User, Logger: svcCtx.Logger, ErrorSummary: diagnostic.Summary,
	})
	return &GRPC{addr: addr, server: rpc}
}

func (s *GRPC) Listen() (net.Listener, error) {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return nil, fmt.Errorf("listen gRPC %s: %w", s.addr, err)
	}
	return listener, nil
}

func (s *GRPC) Serve(listener net.Listener) error {
	if err := s.server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("serve gRPC: %w", err)
	}
	return nil
}

func (s *GRPC) Shutdown(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.server.GracefulStop()
		close(done)
	}()

	select {
	case <-done:
		return nil
	case <-ctx.Done():
		s.server.Stop()
		return fmt.Errorf("shutdown gRPC server: %w", ctx.Err())
	}
}
