package server

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"testing"
	"time"

	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/svc"
)

type pendingLookup struct {
	started chan struct{}
	release chan struct{}
}

func (p pendingLookup) GetByID(ctx context.Context, id uint64) (model.User, error) {
	close(p.started)
	select {
	case <-p.release:
		return model.User{ID: id, Name: "Alice"}, nil
	case <-ctx.Done():
		return model.User{}, ctx.Err()
	}
}

func TestShutdownDrainsUserQuery(t *testing.T) {
	users := pendingLookup{started: make(chan struct{}), release: make(chan struct{})}
	api, err := NewHTTP("127.0.0.1:0", &svc.ServiceContext{Logger: slog.Default(), Users: users})
	if err != nil {
		t.Fatal(err)
	}
	listener, err := api.Listen()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = api.server.Close() }()
	serving := make(chan error, 1)
	go func() { serving <- api.Serve(listener) }()

	client := &http.Client{Timeout: 5 * time.Second}
	defer client.CloseIdleConnections()
	var wg sync.WaitGroup
	wg.Go(func() {
		res, err := client.Get("http://" + listener.Addr().String() + "/api/v1/users/1")
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = res.Body.Close() }()
		body, err := io.ReadAll(res.Body)
		if err != nil || res.StatusCode != http.StatusOK || string(body) != `{"id":1,"name":"Alice"}` {
			t.Errorf("user response: %d %s %v", res.StatusCode, body, err)
		}
	})
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	select {
	case <-users.started:
	case <-ctx.Done():
		t.Fatal("lookup did not start")
	}
	stopped := make(chan error, 1)
	go func() { stopped <- api.Shutdown(ctx) }()
	// Serve 在监听端口关闭时返回。此时在途请求仍应有机会完成。
	select {
	case err := <-serving:
		if err != nil {
			t.Fatal(err)
		}
	case <-ctx.Done():
		t.Fatal("listener still open")
	}
	close(users.release)
	wg.Wait()
	if err := <-stopped; err != nil {
		t.Fatal(err)
	}
}
