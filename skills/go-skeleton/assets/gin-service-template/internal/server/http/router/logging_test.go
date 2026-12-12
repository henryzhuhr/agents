package router_test

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/server/http/router"
	"example.com/gin-layout/internal/store"
	"example.com/gin-layout/internal/svc"
	"example.com/gin-layout/pkg/logger"
	"example.com/gin-layout/pkg/logger/handler"
)

type unavailableCache struct{ redis.UniversalClient }

func (unavailableCache) Get(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult("", errors.New("private-marker redis"))
}

func TestRequestDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(&buf), zapcore.DebugLevel)
	log := slog.New(handler.NewZap(core, handler.Options{ContextAttrs: logger.ContextAttrs}))
	pool, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pool.Close() }()
	db, err := gorm.Open(mysql.New(mysql.Config{Conn: pool, SkipInitializeWithVersion: true}),
		&gorm.Config{Logger: database.NewQueryLogger(log)})
	if err != nil {
		t.Fatal(err)
	}
	driverErr := &mysqldriver.MySQLError{Number: 1146, Message: "private-marker mysql"}
	mock.ExpectQuery("SELECT .* FROM `t_user`").WillReturnError(driverErr)
	engine, err := router.New(&svc.ServiceContext{
		Logger: log,
		Store:  svc.Stores{User: store.NewCachedUserStore(store.NewUserStore(db), unavailableCache{}, log)},
		Health: func(context.Context) error { return driverErr },
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path     string
		want     int
		messages []string
	}{
		{"/api/v1/users/42", http.StatusInternalServerError, []string{"read user cache", "database query failed", "load user profile", "http request"}},
		{"/readyz", http.StatusServiceUnavailable, []string{"readiness check failed"}},
	} {
		buf.Reset()
		req := httptest.NewRequest(http.MethodGet, tc.path, nil)
		req.Header.Set("X-Request-ID", "request-42")
		res := httptest.NewRecorder()
		engine.ServeHTTP(res, req)
		logs := buf.String()
		if res.Code != tc.want || strings.Contains(res.Body.String()+logs, "private-marker") || strings.Contains(logs, "SELECT") {
			t.Fatalf("response=%d %s logs=%s", res.Code, res.Body, logs)
		}
		if strings.Count(logs, `"level":"error"`) != 1 || !strings.Contains(logs, "mysql error 1146") {
			t.Fatalf("expected one sanitized error: %s", logs)
		}
		lines := strings.Split(strings.TrimSpace(logs), "\n")
		if len(lines) != len(tc.messages) {
			t.Fatal(logs)
		}
		for i, msg := range tc.messages {
			if !strings.Contains(lines[i], msg) || strings.Count(lines[i], `"request_id":`) != 1 || !strings.Contains(lines[i], `"request_id":"request-42"`) {
				t.Fatal(lines[i])
			}
		}
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatal(err)
	}
}
