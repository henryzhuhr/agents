package order_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/gin-gonic/gin"
	mysqldriver "github.com/go-sql-driver/mysql"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/server/http/handler/order"
	"example.com/gin-layout/internal/store"
	"example.com/gin-layout/internal/svc"
)

func TestCreateOrderTransaction(t *testing.T) {
	for _, tc := range []struct {
		name    string
		number  uint16
		message string
		status  int
	}{
		{"missing before insert", 0, "", http.StatusNotFound},
		{"lock timeout", 1205, "lock wait timeout", http.StatusInternalServerError},
		{"item failure", 1062, "duplicate", http.StatusInternalServerError},
		{"created", 0, "", http.StatusCreated},
		{"other foreign key", 1452, "CONSTRAINT `fk_t_order_user_group` FOREIGN KEY", http.StatusInternalServerError},
		{"driver error", 1213, "deadlock", http.StatusInternalServerError},
		{"unexpected FK after lock", 1452, "CONSTRAINT `fk_t_order_user` FOREIGN KEY", http.StatusInternalServerError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pool, mock, err := sqlmock.New()
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = pool.Close() }()
			mock.ExpectQuery("SELECT @@SESSION[.]innodb_lock_wait_timeout").WillReturnRows(sqlmock.NewRows([]string{"timeout"}).AddRow(37))
			const setTimeout = "SET SESSION innodb_lock_wait_timeout = [?]"
			mock.ExpectExec(setTimeout).WithArgs(2).WillReturnResult(sqlmock.NewResult(0, 0))
			mock.ExpectBegin()
			rows := sqlmock.NewRows([]string{"id"})
			if tc.status != http.StatusNotFound {
				rows.AddRow(1)
			}
			query := mock.ExpectQuery("SELECT .* FROM `t_user` WHERE id = .* FOR SHARE").WithArgs(1, 1)
			const lockTimeout, duplicateItem = 1205, 1062
			driverErr := fmt.Errorf("execute: %w", &mysqldriver.MySQLError{Number: tc.number, Message: "private-marker " + tc.message})
			if tc.number == lockTimeout {
				query.WillReturnError(driverErr)
			} else {
				query.WillReturnRows(rows)
			}
			if tc.status == http.StatusCreated || tc.number == duplicateItem {
				mock.ExpectExec("INSERT INTO `t_order`").WithArgs(1).WillReturnResult(sqlmock.NewResult(7, 1))
				item := mock.ExpectExec("INSERT INTO `t_order_item`").WithArgs(7, "book", 1)
				if tc.number == duplicateItem {
					item.WillReturnError(driverErr)
				} else {
					item.WillReturnResult(sqlmock.NewResult(8, 1))
				}
			} else if tc.number != 0 && tc.number != lockTimeout {
				mock.ExpectExec("INSERT INTO `t_order`").WithArgs(1).WillReturnError(driverErr)
			}
			if tc.status == http.StatusCreated {
				mock.ExpectCommit()
			} else {
				mock.ExpectRollback()
			}
			mock.ExpectExec(setTimeout).WithArgs(37).WillReturnResult(sqlmock.NewResult(0, 0))
			var logs bytes.Buffer
			log := slog.New(slog.NewJSONHandler(&logs, nil))
			db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}), &gorm.Config{DisableAutomaticPing: true, Logger: database.NewQueryLogger(log)})
			if err != nil {
				t.Fatal(err)
			}
			engine := gin.New()
			engine.POST("/orders", order.NewCreateHandler(&svc.ServiceContext{
				Logger: log,
				Store:  svc.Stores{Order: store.NewOrderStore(db)},
			}))
			req := httptest.NewRequest(http.MethodPost, "/orders", strings.NewReader(`{"user_id":1,"items":[{"sku":"book","quantity":1}]}`))
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, req)
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
			if tc.number == 0 && strings.Contains(logs.String(), `"level":"ERROR"`) {
				t.Fatal(logs.String())
			}
			if tc.status == http.StatusInternalServerError {
				got := logs.String()
				if strings.Count(got, `"level":"ERROR"`) != 1 || !strings.Contains(got, fmt.Sprintf("mysql error %d", tc.number)) ||
					strings.Contains(got, "private-marker") || strings.Contains(got, "SQL executed") {
					t.Fatalf("expected one sanitized protocol error: %s", got)
				}
			}
			want := `{"error":"internal server error"}`
			if tc.status == http.StatusNotFound {
				want = `{"error":"user not found"}`
			}
			if tc.status == http.StatusCreated {
				want = `{"id":7,"user_id":1,"items":[{"sku":"book","quantity":1}]}`
			}
			if res.Code != tc.status || res.Body.String() != want {
				t.Fatalf("response %d: %s", res.Code, res.Body)
			}
		})
	}
}

type recordingOrderStore struct{ orders []model.Order }

func (s *recordingOrderStore) Create(_ context.Context, in model.Order) (model.Order, error) {
	s.orders = append(s.orders, in)
	return in, nil
}

func TestSKULengthAfterNormalization(t *testing.T) {
	maximum := strings.Repeat("书", 64)
	for _, tc := range []struct {
		name   string
		sku    string
		status int
	}{
		{"padded 64 runes", "  " + maximum + "\t", http.StatusCreated},
		{"65 runes", "  " + maximum + "A ", http.StatusBadRequest},
		{"spaces only", " \t ", http.StatusBadRequest},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &recordingOrderStore{}
			engine := gin.New()
			engine.POST("/orders", order.NewCreateHandler(&svc.ServiceContext{Store: svc.Stores{Order: repo}}))
			body, err := json.Marshal(map[string]any{"user_id": 1, "items": []map[string]any{{"sku": tc.sku, "quantity": 1}}})
			if err != nil {
				t.Fatal(err)
			}
			res := httptest.NewRecorder()
			engine.ServeHTTP(res, httptest.NewRequest(http.MethodPost, "/orders", bytes.NewReader(body)))
			if res.Code != tc.status {
				t.Fatalf("status=%d body=%s", res.Code, res.Body)
			}
			if tc.status == http.StatusCreated {
				if len(repo.orders) != 1 || repo.orders[0].Items[0].SKU != maximum || !strings.Contains(res.Body.String(), `"sku":"`+maximum+`"`) {
					t.Fatal("SKU was not normalized consistently")
				}
			} else if len(repo.orders) != 0 {
				t.Fatal("persisted invalid SKU")
			}
		})
	}
}
