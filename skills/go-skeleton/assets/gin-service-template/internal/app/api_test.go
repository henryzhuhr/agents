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
	"example.com/gin-layout/internal/mysqltest"
	"example.com/gin-layout/internal/server"
	"example.com/gin-layout/internal/svc"
)

func TestStartupClosesMySQLOnFailure(t *testing.T) {
	for _, tc := range []struct {
		name    string
		partial bool
		want    string
	}{
		{"incomplete migration", true, "003"},
		{"later resource", false, "infra.redis.mode"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := mysqltest.New(t, "../..")
			cfg := config.Config{Infra: config.InfraConfig{MySQL: db.Config}}
			if tc.partial {
				db.Apply(t, "migrations/001_create_user_order_tables.sql")
			} else {
				db.Migrate(t)
				cfg.Infra.Redis = &config.RedisConfig{Mode: "invalid"}
			}
			// 管理连接没有选择测试库，关闭建表连接后只应剩下应用自己的会话。
			if err := db.Pool.Close(); err != nil {
				t.Fatal(err)
			}
			api, err := New(cfg, slog.Default())
			if api != nil {
				_ = api.resources.Close()
				t.Fatal("unexpected startup success")
			}
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("unexpected startup error: %v", err)
			}
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			for {
				var n int
				err := db.Admin.QueryRowContext(ctx, "SELECT COUNT(*) FROM performance_schema.threads WHERE PROCESSLIST_DB=?", db.Config.Database).Scan(&n)
				if err != nil {
					t.Fatal(err)
				}
				if n == 0 {
					return
				}
				select {
				case <-ctx.Done():
					t.Fatalf("%d MySQL sessions remained open", n)
				case <-time.After(10 * time.Millisecond):
				}
			}
		})
	}
}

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
	service := &svc.ServiceContext{Logger: log}
	httpServer, err := server.NewHTTP(addr, service)
	if err != nil {
		t.Fatal(err)
	}
	// 让第二个监听器与第一个争用同一端口。
	api := &App{httpServer: httpServer, grpcServer: server.NewGRPC(addr, service), resources: &infra.Resources{}, logger: log}
	resource := &testResource{}
	api.resources.Add("test", resource, nil, infra.Degradable)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	if err := api.Run(ctx); err == nil || !strings.Contains(err.Error(), "listen gRPC") {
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
