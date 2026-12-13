// Command grpc runs the user RPC with an in-memory store and no HTTP listener.
package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"example.com/gin-layout/internal/server/grpc"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	"example.com/gin-layout/internal/store/memory"
	"example.com/gin-layout/pkg/logger"
)

const exitUsage = 2

func listenAddr(args []string) (string, error) {
	flags := flag.NewFlagSet("grpc", flag.ContinueOnError)
	addr := flags.String("addr", "127.0.0.1:9090", "gRPC listen address (overrides GRPC_ADDR)")
	if value := os.Getenv("GRPC_ADDR"); value != "" {
		*addr = value
	}
	if err := flags.Parse(args); err != nil {
		return "", err
	}
	if flags.NArg() != 0 || strings.TrimSpace(*addr) == "" {
		flags.Usage()
		return "", errors.New("expected grpc [-addr host:port]")
	}
	return *addr, nil
}

func serve(ctx context.Context, s *grpcserver.Server, l net.Listener) error {
	done := make(chan error, 1)
	go func() { done <- s.Serve(l) }()
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
	}
	const grace = 5 * time.Second
	shutdown, cancel := context.WithTimeout(context.Background(), grace)
	defer cancel()
	return errors.Join(s.Shutdown(shutdown), <-done)
}

func run(addr string) (err error) {
	log, closeLog, err := logger.New(logger.Config{})
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, closeLog()) }()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	s := grpcserver.New(addr, &userhandler.Server{Users: memory.DemoUsers(), Logger: log})
	l, err := s.Listen()
	if err != nil {
		return err
	}
	log.Info("gRPC listening", "address", l.Addr().String())
	return serve(ctx, s, l)
}

func main() {
	addr, err := listenAddr(os.Args[1:])
	if errors.Is(err, flag.ErrHelp) {
		return
	}
	if err != nil {
		os.Exit(exitUsage)
	}
	if err := run(addr); err != nil {
		slog.Error("gRPC stopped", "error", err)
		os.Exit(1)
	}
}
