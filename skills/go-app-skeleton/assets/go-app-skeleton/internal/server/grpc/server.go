// Package grpcserver 在独立和双协议入口之间共享 gRPC 配置与生命周期。
package grpcserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"time"

	"google.golang.org/grpc"

	"example.com/gin-layout/internal/diagnostic"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	"example.com/gin-layout/internal/server/grpc/interceptor"
	userv1 "example.com/gin-layout/pkg/grpc/user/v1"
)

type Server struct {
	addr   string
	server *grpc.Server
}

// 未收到 HTTP/2 前言的连接也会阻塞 Stop。建连时限应短于两个入口的停机窗口。
const handshakeTimeout = 2 * time.Second

func New(addr string, users *userhandler.Server) *Server {
	rpc := grpc.NewServer(
		grpc.ConnectionTimeout(handshakeTimeout),
		grpc.ChainUnaryInterceptor(interceptor.AccessLog(users.Logger), interceptor.Recovery(users.Logger)),
	)
	userv1.RegisterUserServiceServer(rpc, users)
	return &Server{addr: addr, server: rpc}
}

func (s *Server) Listen() (net.Listener, error) {
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return nil, diagnostic.Wrap("listen gRPC", diagnostic.Summary(err), err)
	}
	return listener, nil
}

func (s *Server) Serve(listener net.Listener) error {
	if err := s.server.Serve(listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("serve gRPC: %w", err)
	}
	return nil
}

func (s *Server) Shutdown(ctx context.Context) error {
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
