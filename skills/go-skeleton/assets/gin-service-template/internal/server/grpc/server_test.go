package grpcserver

import (
	"context"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"

	"example.com/gin-layout/internal/model"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	userv1 "example.com/gin-layout/pkg/grpc/user/v1"
	"example.com/gin-layout/pkg/logger/handler"
)

type panicUserStore struct{}

func (panicUserStore) GetByID(_ context.Context, id uint64) (model.User, error) {
	if id == 1 {
		panic("private detail")
	}
	return model.User{ID: id, Name: "Alice"}, nil
}

func TestGRPCRecovery(t *testing.T) {
	core, logs := observer.New(zapcore.InfoLevel)
	server := New("", &userhandler.Server{
		Logger: slog.New(handler.NewZap(core, handler.Options{})),
		Users:  panicUserStore{},
	})
	listener := bufconn.Listen(1 << 20)
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	t.Cleanup(func() {
		server.server.Stop()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	conn, err := grpc.NewClient("passthrough:///test", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) { return listener.DialContext(ctx) }))
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := conn.Close(); err != nil {
			t.Error(err)
		}
	}()
	client := userv1.NewUserServiceClient(conn)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err = client.GetProfile(ctx, &userv1.GetProfileRequest{Id: 1})
	if status.Code(err) != codes.Internal || status.Convert(err).Message() != "internal server error" {
		t.Fatalf("unexpected RPC error: %v", err)
	}
	entries := logs.TakeAll()
	if len(entries) != 2 || entries[0].Level != zapcore.ErrorLevel || entries[1].Message != "grpc request" {
		t.Fatalf("expected recovery and access logs: %v", entries)
	}
	for _, entry := range entries {
		fields := entry.ContextMap()
		if fields["method"] != userv1.UserService_GetProfile_FullMethodName || fields["code"] != "Internal" {
			t.Fatal(fields)
		}
	}
	fields := entries[0].ContextMap()
	stack, _ := fields["stack"].(string)
	if fields["error"] != "panic" || fields["panic_type"] != "string" || strings.Contains(stack, "private detail") || !strings.Contains(stack, "panicUserStore.GetByID") {
		t.Fatal(fields)
	}
	profile, err := client.GetProfile(ctx, &userv1.GetProfileRequest{Id: 2})
	if err != nil || profile.GetName() != "Alice" {
		t.Fatalf("next RPC failed: %v %v", profile, err)
	}
	_, err = client.GetProfile(ctx, &userv1.GetProfileRequest{})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("changed normal error: %v", err)
	}
}

func TestShutdownDuringHandshake(t *testing.T) {
	s := New("127.0.0.1:0", &userhandler.Server{Logger: slog.Default()})
	listener, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { done <- s.Serve(listener) }()
	// 只读取第一帧，确认连接已被接收，故意不发送客户端前言。
	conn, err := net.DialTimeout("tcp", listener.Addr().String(), time.Second)
	if err != nil {
		s.server.Stop()
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(); s.server.Stop() }()
	if err := conn.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	var header [9]byte
	if _, err := io.ReadFull(conn, header[:]); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	stopped := make(chan error, 1)
	go func() { stopped <- s.Shutdown(ctx) }()
	select {
	case err := <-stopped:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("unfinished handshake blocked shutdown")
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
