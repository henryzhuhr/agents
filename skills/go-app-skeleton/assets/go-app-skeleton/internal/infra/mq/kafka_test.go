package mq

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"testing"
	"testing/synctest"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// 接受 Kafka 的握手请求，但不返回 ApiVersions 响应。
func silentBroker(context.Context, string, string) (net.Conn, error) {
	client, broker := net.Pipe()
	go func() {
		_, _ = io.Copy(io.Discard, broker)
		_ = broker.Close()
	}()
	return client, nil
}

func TestKafkaStartupHandshakeTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		const timeout = 150 * time.Millisecond
		start := time.Now()
		r, err := NewKafka(t.Context(), KafkaConfig{PingTimeout: timeout}, slog.New(slog.DiscardHandler), kgo.Dialer(silentBroker))
		if r != nil || !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("expected startup timeout, got %v, %v", r, err)
		}
		if elapsed := time.Since(start); elapsed != timeout {
			t.Fatalf("startup including cleanup took %v, want %v", elapsed, timeout)
		}
	})
}

func TestKafkaPingCancellationAndClose(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		client, err := kgo.NewClient(kgo.Dialer(silentBroker))
		if err != nil {
			t.Fatal(err)
		}
		r := &kafkaResource{client: client, inflight: make(chan struct{}, 1)}
		start := time.Now()
		ctx, cancel := context.WithCancel(t.Context())
		first := make(chan error, 1)
		go func() { first <- r.Ping(ctx) }()
		synctest.Wait() // 让首个探测进入握手。
		cancel()
		if err := <-first; !errors.Is(err, context.Canceled) {
			t.Fatalf("cancelled probe: %v", err)
		}

		// 首次握手尚未退出，后续探测只能在自己的期限内排队。
		const timeout = 100 * time.Millisecond
		queued, stop := context.WithTimeout(t.Context(), timeout)
		defer stop()
		if err := r.Ping(queued); !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("queued probe: %v", err)
		}
		if len(r.inflight) != 1 {
			t.Fatal("handshake no longer occupies the probe slot")
		}
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
		if len(r.inflight) != 0 || time.Since(start) != timeout {
			t.Fatal("close did not drain the handshake immediately")
		}
		if err := r.Ping(t.Context()); !errors.Is(err, kgo.ErrClientClosed) {
			t.Fatalf("probe after close: %v", err)
		}
	})
}
