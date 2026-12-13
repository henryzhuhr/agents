package main

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/status"

	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/server/grpc"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	userservice "example.com/gin-layout/internal/service/user"
	"example.com/gin-layout/internal/store/memory"
	pb "example.com/gin-layout/pkg/grpc/user/v1"
)

func standaloneClient(t *testing.T, users userservice.Reader) pb.UserServiceClient {
	t.Helper()
	s := grpcserver.New("127.0.0.1:0", &userhandler.Server{Users: users, Logger: slog.Default()})
	l, err := s.Listen()
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan error, 1)
	t.Cleanup(func() {
		cancel()
		select {
		case err := <-done:
			if err != nil {
				t.Error(err)
			}
		case <-time.After(6 * time.Second):
			t.Error("shutdown timed out")
		}
	})
	go func() { done <- serve(ctx, s, l) }()
	conn, err := grpc.NewClient(l.Addr().String(), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewUserServiceClient(conn)
}

func TestStandalone(t *testing.T) {
	client := standaloneClient(t, memory.DemoUsers())
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for id, want := range map[uint64]codes.Code{0: codes.InvalidArgument, 1: codes.OK, 2: codes.NotFound} {
		got, err := client.GetProfile(ctx, &pb.GetProfileRequest{Id: id})
		if status.Code(err) != want || want == codes.OK && got.GetName() != "Alice" {
			t.Fatal(id, got, err)
		}
	}
}

type blockingUsers struct {
	started  chan struct{}
	finished chan error
}

func (users blockingUsers) GetByID(ctx context.Context, _ uint64) (model.User, error) {
	close(users.started)
	<-ctx.Done()
	users.finished <- ctx.Err()
	return model.User{}, ctx.Err()
}

func TestStandaloneCancellation(t *testing.T) {
	users := blockingUsers{started: make(chan struct{}), finished: make(chan error, 1)}
	client := standaloneClient(t, users)
	testCtx, stop := context.WithTimeout(t.Context(), 5*time.Second)
	defer stop()
	ctx, cancel := context.WithCancel(testCtx)
	defer cancel()
	result := make(chan error, 1)
	go func() {
		_, err := client.GetProfile(ctx, &pb.GetProfileRequest{Id: 1})
		result <- err
	}()
	select {
	case <-users.started:
		cancel()
	case <-testCtx.Done():
		t.Fatal("lookup did not start")
	}
	select {
	case err := <-users.finished:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("lookup cancellation: %v", err)
		}
	case <-testCtx.Done():
		t.Fatal("client cancellation did not reach the reader")
	}
	if err := <-result; status.Code(err) != codes.Canceled {
		t.Fatalf("client status: %v", err)
	}
}
