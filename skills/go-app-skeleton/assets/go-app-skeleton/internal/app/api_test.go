package app

import (
	"context"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra"
)

type testResource struct{ closed bool }

func (r *testResource) Close() error { r.closed = true; return nil }

func TestSecondListenerFailure(t *testing.T) {
	reserved, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := reserved.Addr().String()
	if err := reserved.Close(); err != nil {
		t.Fatal(err)
	}
	log := slog.New(slog.DiscardHandler)
	api, err := New(t.Context(), config.Config{
		HTTP: config.HTTPConfig{Addr: addr}, GRPC: config.GRPCConfig{Addr: addr},
	}, log)
	if err != nil {
		t.Fatal(err)
	}
	// 让第二个监听器与第一个争用同一端口。
	resource := &testResource{}
	api.resources.Add("test", resource, nil, infra.Degradable)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := api.Run(ctx); err == nil || !strings.Contains(err.Error(), "listen gRPC") || strings.Contains(err.Error(), addr) {
		t.Fatalf("expected gRPC bind failure, got %v", err)
	}
	if !resource.closed {
		t.Fatal("resource not released")
	}
	rebound, err := net.Listen("tcp", addr)
	if err != nil {
		t.Fatalf("HTTP listener leaked: %v", err)
	}
	_ = rebound.Close()
}
