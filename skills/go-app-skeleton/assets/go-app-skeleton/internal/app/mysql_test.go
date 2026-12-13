package app

import (
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra"
	"example.com/gin-layout/internal/model"
	"example.com/gin-layout/internal/service/user"
)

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

// 仅在指定的测试 MySQL 创建临时库。上锁连接与应用连接池分离。
func TestMySQLProfile(t *testing.T) {
	addr := os.Getenv("MYSQL_TEST_ADDR")
	if addr == "" {
		t.Skip("set MYSQL_TEST_ADDR to run MySQL integration tests")
	}
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	cfg := mysql.NewConfig()
	cfg.Net, cfg.Addr = "tcp", addr
	cfg.User, cfg.Passwd = "root", os.Getenv("MYSQL_TEST_PASSWORD")
	cfg.Timeout, cfg.ReadTimeout, cfg.WriteTimeout = 3*time.Second, 5*time.Second, 5*time.Second
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = admin.Close() }()
	ctx := t.Context()
	conn, err := admin.Conn(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	exec := func(q string) {
		t.Helper()
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	name := fmt.Sprintf("profile_test_%d", time.Now().UnixNano())
	db := &config.MySQLConfig{
		Host:     host,
		Port:     port,
		User:     cfg.User,
		Password: cfg.Passwd,
		Database: name,
	}
	// 指定的数据库不可用时启动失败，日志保留错误码，不暴露库名。
	api, err := New(ctx, config.Config{Infra: config.InfraConfig{MySQL: db}}, slog.Default())
	if api != nil || err == nil || !strings.Contains(err.Error(), "mysql error 1049") || strings.Contains(err.Error(), name) {
		t.Fatalf("missing database: %v", err)
	}
	exec("CREATE DATABASE " + name)
	defer exec("DROP DATABASE " + name)
	exec("USE " + name)
	resources := &infra.Resources{}
	defer func() { _ = resources.Close() }()
	users, err := openResources(ctx, config.InfraConfig{MySQL: db}, slog.Default(), resources)
	if err != nil {
		t.Fatal(err)
	}
	if err := resources.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	profile := user.NewProfileService(ctx, users)
	// 连接仅需空库。缺少表或记录都不能悄悄读出内存用户。
	if _, err := profile.Get(1); err == nil {
		t.Fatal("expected a missing table error")
	}
	ddl, err := os.ReadFile("../../migrations/001_create_user.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(string(ddl))
	if _, err := profile.Get(1); !errors.Is(err, model.ErrUserNotFound) {
		t.Fatalf("missing user: %v", err)
	}
	exec("INSERT INTO t_user (id,name) VALUES (1,'Bob')")
	seed, err := os.ReadFile("../../seeds/dev/001_seed_demo_user.sql")
	if err != nil {
		t.Fatal(err)
	}
	exec(string(seed))
	exec("LOCK TABLES t_user WRITE")
	_, err = profile.Get(1)
	exec("UNLOCK TABLES")
	var me *mysql.MySQLError
	if !errors.As(err, &me) || me.Number != 1205 {
		t.Fatalf("metadata lock timeout: %v", err)
	}
	if got, err := profile.Get(1); err != nil || got.Name != "Bob" {
		t.Fatalf("profile after unlock: %+v %v", got, err)
	}
	if err := resources.Close(); err != nil {
		t.Fatal(err)
	}
	if resources.Ping(ctx) == nil {
		t.Fatal("closed pool remained ready")
	}
}
