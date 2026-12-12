// Command grpc runs the user RPC with an in-memory store and no HTTP listener.
package main

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"

	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	"example.com/gin-layout/internal/server/grpc/interceptor"
	userservice "example.com/gin-layout/internal/service/user"
	"example.com/gin-layout/internal/store/memory"
	pb "example.com/gin-layout/pkg/grpc/user/v1"
	"example.com/gin-layout/pkg/logger"
)

func demoUsers() memory.Users {
	return memory.Users{1: {ID: 1, Name: "Alice"}}
}

func serve(ctx context.Context, l net.Listener, log *slog.Logger, users userservice.Reader) error {
	s := grpc.NewServer(grpc.ChainUnaryInterceptor(interceptor.AccessLog(log), interceptor.Recovery(log)))
	pb.RegisterUserServiceServer(s, &userhandler.Server{
		Users: users, Logger: log,
	})
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	const grace = 5 * time.Second
	timer := time.AfterFunc(grace, s.Stop)
	defer timer.Stop()
	s.GracefulStop()
	err := <-done
	if errors.Is(err, grpc.ErrServerStopped) {
		return nil
	}
	return err
}

func run() (err error) {
	log, closeLog, err := logger.New(logger.Config{})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeLog()) }()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	addr := os.Getenv("GRPC_ADDR")
	if addr == "" {
		addr = "127.0.0.1:9090"
	}
	l, err := net.Listen("tcp", addr)
	if err != nil {
		return err
	}
	log.Info("gRPC listening", "address", l.Addr().String())
	return serve(ctx, l, log, demoUsers())
}

func main() {
	if err := run(); err != nil {
		slog.Error("gRPC stopped", "error", err)
		os.Exit(1)
	}
}
