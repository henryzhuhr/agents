package store_test

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"

	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/mysqltest"
	orderservice "example.com/gin-layout/internal/service/order"
	"example.com/gin-layout/internal/store"
	"example.com/gin-layout/internal/svc"
)

func orderDatabase(t *testing.T) *mysqltest.DB {
	t.Helper()
	db := mysqltest.New(t, "../..")
	db.Migrate(t)
	if _, err := db.Pool.Exec("INSERT INTO t_user(id,name) VALUES (1,'Alice')"); err != nil {
		t.Fatal(err)
	}
	return db
}

func assertOrderCounts(t *testing.T, db *mysqltest.DB, want int) {
	t.Helper()
	var orders, items int
	err := db.Pool.QueryRow("SELECT (SELECT COUNT(*) FROM t_order), (SELECT COUNT(*) FROM t_order_item)").Scan(&orders, &items)
	if err != nil || orders != want || items != want {
		t.Fatalf("orders=%d items=%d want=%d err=%v", orders, items, want, err)
	}
}

func TestOrderQuantityRollback(t *testing.T) {
	db := orderDatabase(t)
	client := openStoreDB(t, db, slog.Default())
	_, err := store.NewOrderStore(client).Create(t.Context(), model.Order{UserID: 1, Items: []model.OrderItem{
		{SKU: "book", Quantity: 1}, {SKU: "invalid", Quantity: 0},
	}})
	var me *mysqldriver.MySQLError
	if !errors.As(err, &me) || me.Number != 3819 {
		t.Fatalf("expected check constraint: %v", err)
	}
	assertOrderCounts(t, db, 0)
}

type deletion struct {
	db      *mysqltest.DB
	tx      *sql.Tx
	service *orderservice.CreateService
	logs    bytes.Buffer
}

// 删除事务占一个连接，另一个连接供下单和会话恢复检查复用。
func beginDeletion(t *testing.T) *deletion {
	t.Helper()
	db := orderDatabase(t)
	db.Pool.SetMaxOpenConns(2)
	tx, err := db.Pool.BeginTx(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tx.Rollback() })
	if _, err := tx.Exec("DELETE FROM t_user WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	d := &deletion{db: db, tx: tx}
	client := openStoreDB(t, db, slog.New(slog.NewJSONHandler(&d.logs, nil)))
	d.service = orderservice.NewCreateService(t.Context(), &svc.ServiceContext{Store: svc.Stores{Order: store.NewOrderStore(client)}})
	return d
}

func (d *deletion) create() error {
	_, err := d.service.Create(1, []model.OrderItem{{SKU: "book", Quantity: 1}})
	return err
}

func (d *deletion) startWaiting(t *testing.T) <-chan error {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- d.create() }()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	for !d.db.WaitingForUser(t, ctx) {
		select {
		case err := <-done:
			t.Fatalf("order completed before lock release: %v", err)
		case <-ctx.Done():
			t.Fatal(ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
	return done
}

func TestOrderConcurrentUserDelete(t *testing.T) {
	for _, tc := range []struct {
		name      string
		finish    func(*sql.Tx) error
		wantErr   error
		wantCount int
	}{
		{"delete committed", (*sql.Tx).Commit, model.ErrUserNotFound, 0},
		{"delete rolled back", (*sql.Tx).Rollback, nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := beginDeletion(t)
			done := d.startWaiting(t)
			if err := tc.finish(d.tx); err != nil {
				t.Fatal(err)
			}
			if err := <-done; !errors.Is(err, tc.wantErr) {
				t.Fatalf("order result=%v want=%v", err, tc.wantErr)
			}
			if strings.Contains(d.logs.String(), `"level":"ERROR"`) {
				t.Fatal(d.logs.String())
			}
			assertOrderCounts(t, d.db, tc.wantCount)
		})
	}
}

type session struct {
	id      uint64
	timeout int
}

func (d *deletion) readSession(t *testing.T) session {
	t.Helper()
	var v session
	if err := d.db.Pool.QueryRow("SELECT CONNECTION_ID(), @@SESSION.innodb_lock_wait_timeout").Scan(&v.id, &v.timeout); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestOrderLockWaitTimeout(t *testing.T) {
	t.Run("longer session limit", func(t *testing.T) { checkOrderTimeout(t, 37, 3*time.Second) })
	t.Run("shorter session limit", func(t *testing.T) { checkOrderTimeout(t, 1, 2*time.Second) })
}

func checkOrderTimeout(t *testing.T, seconds int, maxWait time.Duration) {
	t.Helper()
	d := beginDeletion(t)
	if _, err := d.db.Pool.Exec("SET SESSION innodb_lock_wait_timeout = ?", seconds); err != nil {
		t.Fatal(err)
	}
	before := d.readSession(t)
	if before.timeout != seconds {
		t.Fatalf("initial session timeout=%d", before.timeout)
	}
	start := time.Now()
	// 保持删除事务未提交，确保等待由 MySQL 主动终止。
	err := <-d.startWaiting(t)
	elapsed := time.Since(start)
	var mysqlErr *mysqldriver.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1205 || elapsed >= maxWait {
		t.Fatalf("expected MySQL 1205 before %s, got %v after %s", maxWait, err, elapsed)
	}
	if d.db.WaitingForUser(t, t.Context()) {
		t.Fatal("server still waiting for user lock")
	}
	if after := d.readSession(t); after != before {
		t.Fatalf("session changed: %+v -> %+v", before, after)
	}
	assertOrderCounts(t, d.db, 0)
	if err := d.tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := d.create(); err != nil {
		t.Fatalf("retry: %v", err)
	}
	assertOrderCounts(t, d.db, 1)
}
