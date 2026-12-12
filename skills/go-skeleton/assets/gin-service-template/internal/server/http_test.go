package server

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"example.com/gin-layout/internal/model"
	orderservice "example.com/gin-layout/internal/service/order"
	"example.com/gin-layout/internal/svc"
)

type budgetStore struct{ deadline time.Time }

func (s *budgetStore) Create(ctx context.Context, order model.Order) (model.Order, error) {
	s.deadline, _ = ctx.Deadline()
	return order, nil
}

func TestOrderResponseBudget(t *testing.T) {
	store := &budgetStore{}
	service := &svc.ServiceContext{Logger: slog.Default(), Store: svc.Stores{Order: store}}
	api, err := NewHTTP("127.0.0.1:0", service)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	_, err = orderservice.NewCreateService(t.Context(), service).Create(1, []model.OrderItem{{SKU: "book", Quantity: 1}})
	if err != nil || store.deadline.IsZero() {
		t.Fatalf("missing order deadline: %v", err)
	}
	// 请求体可能耗尽读取时限。下单后还要恢复数据库会话、编码并写出响应。
	remaining := api.server.WriteTimeout - api.server.ReadTimeout - store.deadline.Sub(start)
	if remaining < time.Second {
		t.Fatalf("only %s left after reading the body and processing the order", remaining)
	}
}
