package order

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/svc"
)

type blockedStore struct{}

func (blockedStore) Create(ctx context.Context, _ model.Order) (model.Order, error) {
	<-ctx.Done()
	return model.Order{}, ctx.Err()
}

func TestCreateDeadline(t *testing.T) {
	for _, tc := range []struct {
		name         string
		parent, want time.Duration
	}{
		{"no parent deadline", 0, 3 * time.Second},
		{"shorter parent", time.Second, time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ctx := context.Background()
				if tc.parent > 0 {
					var cancel context.CancelFunc
					ctx, cancel = context.WithTimeout(ctx, tc.parent)
					defer cancel()
				}
				svcCtx := &svc.ServiceContext{Store: svc.Stores{Order: blockedStore{}}}
				start := time.Now()
				_, err := NewCreateService(ctx, svcCtx).Create(1, []model.OrderItem{{SKU: "book", Quantity: 1}})
				if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != tc.want {
					t.Fatalf("elapsed=%v err=%v", time.Since(start), err)
				}
			})
		})
	}
}
