// Package mysqltest 为集成测试创建隔离的 MySQL 8.4 数据库。
package mysqltest

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"net"
	"os"
	"strconv"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"

	"example.com/gin-layout/internal/config"
)

// DB 分离管理连接和当前测试库。只有测试用连接开启多语句执行。
type DB struct {
	Admin  *sql.DB
	Pool   *sql.DB
	Config config.MySQLConfig
	files  fs.FS
}

// New 只在指定测试地址时运行。moduleRoot 指向包含 migrations 的模块根目录。
func New(t *testing.T, moduleRoot string) *DB {
	t.Helper()
	addr := os.Getenv("ORDER_TEST_MYSQL_ADDR")
	if addr == "" {
		t.Skip("set ORDER_TEST_MYSQL_ADDR to run MySQL integration tests")
	}
	host, portText, err := net.SplitHostPort(addr)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(moduleRoot)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = root.Close() })
	cfg := mysql.NewConfig()
	cfg.Net, cfg.Addr = "tcp", addr
	cfg.User, cfg.Passwd = "root", os.Getenv("ORDER_TEST_MYSQL_PASSWORD")
	const (
		dialTimeout = 3 * time.Second
		readTimeout = 15 * time.Second
	)
	cfg.Timeout = dialTimeout
	cfg.ReadTimeout = readTimeout
	cfg.WriteTimeout = readTimeout
	admin, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	name := fmt.Sprintf("order_test_%d", time.Now().UnixNano())
	if _, err := admin.ExecContext(t.Context(), "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := admin.Exec("DROP DATABASE " + name); err != nil {
			t.Error(err)
		}
	})
	cfg.MultiStatements = true
	cfg.DBName = name
	pool, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = pool.Close() })
	return &DB{
		Admin: admin, Pool: pool, files: root.FS(),
		Config: config.MySQLConfig{Host: host, Port: port, User: cfg.User, Password: cfg.Passwd, Database: name},
	}
}

// Apply 执行一个指定文件，供分阶段升级和本地数据测试使用。
func (db *DB) Apply(t *testing.T, file string) {
	t.Helper()
	ddl, err := fs.ReadFile(db.files, file)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.ExecContext(t.Context(), string(ddl)); err != nil {
		t.Fatalf("apply %s: %v", file, err)
	}
}

// Migrate 按文件名排序初始化空库，不加载开发数据。
func (db *DB) Migrate(t *testing.T) {
	t.Helper()
	files, err := fs.Glob(db.files, "migrations/*.sql")
	if err != nil || len(files) == 0 {
		t.Fatalf("list migrations: %v", err)
	}
	for _, file := range files {
		db.Apply(t, file)
	}
}

// WaitingForUser 检查当前测试库是否有订单事务正在等待用户共享锁。
func (db *DB) WaitingForUser(t *testing.T, ctx context.Context) bool {
	t.Helper()
	var waiting bool
	err := db.Admin.QueryRowContext(ctx, `SELECT EXISTS (
 SELECT 1 FROM performance_schema.data_lock_waits w
 JOIN performance_schema.data_locks l ON l.ENGINE_LOCK_ID=w.REQUESTING_ENGINE_LOCK_ID
 WHERE l.OBJECT_SCHEMA=? AND l.OBJECT_NAME='t_user' AND l.LOCK_MODE LIKE 'S%')`, db.Config.Database).Scan(&waiting)
	if err != nil {
		t.Fatal(err)
	}
	return waiting
}
