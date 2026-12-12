package app

import (
	"errors"
	"log/slog"
	"testing"

	mysqldriver "github.com/go-sql-driver/mysql"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/mysqltest"
	orderservice "example.com/gin-layout/internal/service/order"
	userservice "example.com/gin-layout/internal/service/user"
	"example.com/gin-layout/internal/svc"
)

func TestMySQLMetadataLock(t *testing.T) {
	db := mysqltest.New(t, "../..")
	db.Migrate(t)
	db.Apply(t, "seeds/dev/002_seed_demo_user.sql")
	cfg := db.Config
	resource, err := database.NewMySQL(t.Context(), apiMySQLConfig(cfg), slog.Default())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resource.Close() }()
	service := svc.NewServiceContext(slog.Default(), config.Config{}, resource.Client(), resource.Ping)
	blocker, err := db.Pool.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = blocker.Close() }()
	if _, err := blocker.ExecContext(t.Context(), "LOCK TABLES t_user WRITE"); err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = blocker.ExecContext(t.Context(), "UNLOCK TABLES") }()
	profile := func() error {
		_, err := userservice.NewProfileService(t.Context(), service.Store.User).Get(1)
		return err
	}
	order := func() error {
		_, err := orderservice.NewCreateService(t.Context(), service).Create(1, []model.OrderItem{{SKU: "book", Quantity: 1}})
		return err
	}
	for _, op := range []func() error{profile, order} {
		err := op()
		var me *mysqldriver.MySQLError
		if !errors.As(err, &me) || me.Number != 1205 {
			t.Fatalf("expected server timeout: %v", err)
		}
		var waits int
		if err := db.Admin.QueryRow("SELECT COUNT(*) FROM performance_schema.metadata_locks WHERE OBJECT_SCHEMA=? AND LOCK_STATUS='PENDING'", cfg.Database).Scan(&waits); err != nil || waits != 0 {
			t.Fatal(waits, err)
		}
	}
	if _, err := blocker.ExecContext(t.Context(), "UNLOCK TABLES"); err != nil {
		t.Fatal(err)
	}
	var n int
	if err := db.Pool.QueryRow("SELECT COUNT(*) FROM t_order").Scan(&n); err != nil || n != 0 {
		t.Fatalf("partial order after timeout: count=%d err=%v", n, err)
	}
	if err := profile(); err != nil {
		t.Fatal(err)
	}
	if err := order(); err != nil {
		t.Fatal(err)
	}
}

func TestAPIMySQLConfig(t *testing.T) {
	params := map[string]string{"charset": "utf8mb4"}
	cfg := config.MySQLConfig{Params: params}
	got := apiMySQLConfig(cfg)
	if got.Params["lock_wait_timeout"] != "2" || got.Params["charset"] != "utf8mb4" || len(params) != 1 {
		t.Fatalf("API defaults=%v original=%v", got.Params, params)
	}
	params["lock_wait_timeout"] = "1"
	if apiMySQLConfig(cfg).Params["lock_wait_timeout"] != "1" || got.Params["lock_wait_timeout"] != "2" {
		t.Fatal("explicit override lost or params shared")
	}
}

func TestMySQLPoolPolicies(t *testing.T) {
	db := mysqltest.New(t, "../..")
	cfg := db.Config
	var global int
	if err := db.Admin.QueryRow("SELECT @@GLOBAL.lock_wait_timeout").Scan(&global); err != nil {
		t.Fatal(err)
	}
	generic := database.MySQLConfig{Host: cfg.Host, Port: cfg.Port, User: cfg.User, Password: cfg.Password, Database: cfg.Database}
	for _, tc := range []struct {
		name string
		cfg  database.MySQLConfig
		want int
	}{
		{"generic", generic, global},
		{"api", apiMySQLConfig(cfg), 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resource, err := database.NewMySQL(t.Context(), tc.cfg, slog.Default())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = resource.Close() }()
			pool, err := resource.Client().DB()
			if err != nil {
				t.Fatal(err)
			}
			// 同时持有两个连接，确保检查的不只是启动 Ping 使用的会话。
			for range 2 {
				conn, err := pool.Conn(t.Context())
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = conn.Close() }()
				var got int
				if err := conn.QueryRowContext(t.Context(), "SELECT @@SESSION.lock_wait_timeout").Scan(&got); err != nil || got != tc.want {
					t.Fatalf("metadata lock timeout=%d want=%d err=%v", got, tc.want, err)
				}
			}
		})
	}
}
