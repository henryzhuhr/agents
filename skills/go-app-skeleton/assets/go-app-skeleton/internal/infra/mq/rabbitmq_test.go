package mq

import (
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"math"
	"net"
	"testing"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"example.com/gin-layout/internal/infra"
)

const brokerTestTimeout = 8 * time.Second

func testListener(t *testing.T) *net.TCPListener {
	t.Helper()
	l, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	return l
}

func acceptSocket(t *testing.T, l *net.TCPListener) net.Conn {
	t.Helper()
	if err := l.SetDeadline(time.Now().Add(brokerTestTimeout)); err != nil {
		t.Fatal(err)
	}
	conn, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	if err := conn.SetDeadline(time.Now().Add(brokerTestTimeout)); err != nil {
		t.Fatal(err)
	}
	return conn
}

// 仅模拟 AMQP 0-9-1 的连接握手，用真实驱动验证断线通知及重连，不依赖外部 broker。
func handshake(t *testing.T, conn net.Conn) {
	t.Helper()
	readFrame := func() {
		var header [7]byte
		if _, err := io.ReadFull(conn, header[:]); err != nil {
			t.Fatal(err)
		}
		size := binary.BigEndian.Uint32(header[3:])
		if _, err := io.CopyN(io.Discard, conn, int64(size)+1); err != nil {
			t.Fatal(err)
		}
	}
	sendMethod := func(method byte, args string) {
		body := append([]byte{0, 10, 0, method}, args...)
		header := []byte{1, 0, 0}
		size := uint64(len(body))
		if size > math.MaxUint32 {
			t.Fatal("AMQP test frame too large")
			return
		}
		frame := binary.BigEndian.AppendUint32(header, uint32(size))
		frame = append(frame, body...)
		if _, err := conn.Write(append(frame, 0xce)); err != nil {
			t.Fatal(err)
		}
	}
	var protocol [8]byte
	if _, err := io.ReadFull(conn, protocol[:]); err != nil {
		t.Fatal(err)
	}
	sendMethod(10, "\x00\x09\x00\x00\x00\x00\x00\x00\x00\x05PLAIN\x00\x00\x00\x05en_US") // Start
	readFrame()                                                                          // StartOk
	sendMethod(30, "\x00\x00\x00\x02\x00\x00\x00\x0a")                                   // Tune
	readFrame()                                                                          // TuneOk
	readFrame()                                                                          // Open
	sendMethod(41, "\x00")                                                               // OpenOk
}

func TestRabbitMQReconnect(t *testing.T) {
	first, second := testListener(t), testListener(t)
	cfg := RabbitMQConfig{URLs: []string{"amqp://" + first.Addr().String(), "amqp://" + second.Addr().String()}, ConnectTimeout: brokerTestTimeout}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var resource infra.Resource[*amqp.Connection]
	var err error
	started := make(chan struct{})
	go func() {
		defer close(started)
		resource, err = NewRabbitMQ(ctx, cfg, slog.New(slog.DiscardHandler))
	}()
	socket := acceptSocket(t, first)
	handshake(t, socket)
	<-started
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = resource.Close() })
	cancel() // 首次连接成功后，启动上下文结束不影响重连。
	original := resource.Client()
	if err := resource.Ping(t.Context()); err != nil {
		t.Fatal(err)
	}
	_ = first.Close()
	_ = socket.Close()
	// 第一轮所有节点都失败，下一轮仍须继续尝试。
	rejected := acceptSocket(t, second)
	_ = rejected.Close()
	replacement := acceptSocket(t, second)
	// TCP 已建立但 AMQP 尚未就绪。
	if err := resource.Ping(t.Context()); !errors.Is(err, amqp.ErrClosed) {
		t.Fatalf("expected unavailable during handshake: %v", err)
	}
	handshake(t, replacement)
	deadline := time.Now().Add(brokerTestTimeout)
	for resource.Ping(t.Context()) != nil {
		if time.Now().After(deadline) {
			t.Fatal("did not recover")
		}
		time.Sleep(time.Millisecond)
	}
	if resource.Client() == original || !original.IsClosed() {
		t.Fatal("stale connection after failover")
	}

	// 第二次断线后让对端停在握手阶段，Close 必须主动中止拨号并等待后台任务退出。
	_ = replacement.Close()
	stalled := acceptSocket(t, second)
	var header [8]byte
	if _, err := io.ReadFull(stalled, header[:]); err != nil {
		t.Fatal(err)
	}
	if err := stalled.SetReadDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	closed := make(chan error, 1)
	go func() { closed <- resource.Close() }()
	if _, err := stalled.Read(header[:]); !errors.Is(err, io.EOF) {
		t.Fatalf("expected connection close during handshake: %v", err)
	}
	if err := <-closed; err != nil {
		t.Fatal(err)
	}
	if !errors.Is(resource.Ping(t.Context()), amqp.ErrClosed) {
		t.Fatal("closed resource became ready")
	}
}
