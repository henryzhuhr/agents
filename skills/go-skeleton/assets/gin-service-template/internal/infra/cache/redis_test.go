package cache

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"strings"
	"testing"
	"time"
)

func TestNegativeDatabaseRejectedBeforeDial(t *testing.T) {
	for _, suffix := range []string{"/-1", "/0?db=-2"} {
		cfg := RedisConfig{URL: "redis://:private-marker@127.0.0.1:1" + suffix}
		client, err := NewRedis(t.Context(), cfg, slog.Default())
		if client != nil || err == nil || !strings.Contains(err.Error(), "infra.redis.url") || strings.Contains(err.Error(), "private-marker") {
			t.Fatalf("%s: %v", suffix, err)
		}
	}
}

func TestRedisStartupStopsDuringHandshake(t *testing.T) {
	for _, mode := range []string{"redis", "rediss", "cluster", "sentinel"} {
		t.Run(mode, func(t *testing.T) {
			t.Parallel()
			testRedisStartupInterrupted(t, mode)
		})
	}
}

func testRedisStartupInterrupted(t *testing.T, mode string) {
	const (
		probeTimeout = 150 * time.Millisecond
		maxWait      = time.Second
	)
	for _, tt := range []struct {
		name    string
		timeout time.Duration
		want    error
	}{
		{"timeout", probeTimeout, context.DeadlineExceeded},
		{"cancel", defaultRedisPingTimeout, context.Canceled},
	} {
		t.Run(tt.name, func(t *testing.T) {
			listener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = listener.Close() }()
			deadline := time.Now().Add(maxWait)
			if err := listener.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			addr := listener.Addr().String()
			cfg := RedisConfig{PingTimeout: tt.timeout}
			switch mode {
			case "redis", "rediss":
				cfg.URL = mode + "://" + addr + "/0"
			case "cluster":
				cfg.Mode, cfg.Addrs = mode, []string{addr}
			case "sentinel":
				cfg.Mode, cfg.Addrs, cfg.MasterName = mode, []string{addr}, "demo"
			}
			done := make(chan error, 1)
			go func() {
				r, err := NewRedis(ctx, cfg, slog.New(slog.DiscardHandler))
				if r != nil {
					_ = r.Close()
					err = errors.New("unexpected redis client")
				}
				done <- err
			}()

			// 收到握手请求后保持静默，模拟可建立 TCP 连接但不响应的节点。
			conn, err := listener.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = conn.Close() }()
			if err := conn.SetDeadline(deadline); err != nil {
				t.Fatal(err)
			}
			if _, err := io.CopyN(io.Discard, conn, 1); err != nil {
				t.Fatal(err)
			}
			if errors.Is(tt.want, context.Canceled) {
				cancel()
			}
			select {
			case err := <-done:
				if !errors.Is(err, tt.want) {
					t.Fatalf("got %v, want %v", err, tt.want)
				}
			case <-time.After(time.Until(deadline)):
				t.Fatal("startup blocked on handshake or cleanup")
			}
			if _, err := io.Copy(io.Discard, conn); err != nil {
				t.Fatalf("handshake connection not closed: %v", err)
			}
		})
	}
}
