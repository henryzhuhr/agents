package store_test

import (
	"crypto/sha256"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"testing"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"

	"example.com/gin-layout/internal/infra/database"
	"example.com/gin-layout/internal/mysqltest"
	"example.com/gin-layout/internal/store"
)

func openStoreDB(t *testing.T, db *mysqltest.DB, log *slog.Logger) *gorm.DB {
	t.Helper()
	client, err := gorm.Open(mysql.New(mysql.Config{Conn: db.Pool, SkipInitializeWithVersion: true}), &gorm.Config{Logger: database.NewQueryLogger(log)})
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestMySQLQuantityConstraint(t *testing.T) {
	db := mysqltest.New(t, "../..")
	client := openStoreDB(t, db, slog.Default())
	checkRejected := func(reason string) {
		t.Helper()
		err := store.CheckSchema(t.Context(), client)
		if err == nil || !strings.Contains(err.Error(), "003") {
			t.Fatalf("expected migration 003 diagnostic for %s, got %v", reason, err)
		}
	}
	db.Apply(t, "migrations/001_create_user_order_tables.sql")
	checkRejected("missing migration")
	db.Apply(t, "migrations/003_check_order_item_quantity.sql")
	if err := store.CheckSchema(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec("ALTER TABLE t_order_item ALTER CHECK chk_order_item_quantity NOT ENFORCED"); err != nil {
		t.Fatal(err)
	}
	checkRejected("disabled constraint")
	if _, err := db.Pool.Exec(`ALTER TABLE t_order_item DROP CHECK chk_order_item_quantity;
		ALTER TABLE t_order_item ADD CONSTRAINT chk_order_item_quantity CHECK (quantity >= 0)`); err != nil {
		t.Fatal(err)
	}
	checkRejected("weaker constraint with the same name")
}

func TestMySQLSchema(t *testing.T) {
	db := mysqltest.New(t, "../..")
	client := openStoreDB(t, db, slog.Default())
	if store.CheckSchema(t.Context(), client) == nil {
		t.Fatal("accepted empty schema")
	}
	db.Migrate(t)
	if err := store.CheckSchema(t.Context(), client); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Pool.Exec("ALTER TABLE t_user DROP COLUMN name"); err != nil {
		t.Fatal(err)
	}
	if store.CheckSchema(t.Context(), client) == nil {
		t.Fatal("accepted missing user column")
	}
}

func TestMySQLDevelopmentSeed(t *testing.T) {
	db := mysqltest.New(t, "../..")
	db.Migrate(t)
	var count int
	if err := db.Pool.QueryRow("SELECT COUNT(*) FROM t_user").Scan(&count); err != nil || count != 0 {
		t.Fatalf("users before seeding=%d, err=%v", count, err)
	}
	const seed = "seeds/dev/002_seed_demo_user.sql"
	assertName := func(want string) {
		t.Helper()
		var got string
		if err := db.Pool.QueryRow("SELECT name FROM t_user WHERE id=1").Scan(&got); err != nil || got != want {
			t.Fatalf("user=%q, want=%q, err=%v", got, want, err)
		}
	}
	db.Apply(t, seed)
	assertName("Alice")
	if _, err := db.Pool.Exec("UPDATE t_user SET name='Existing' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	db.Apply(t, seed)
	assertName("Existing")
}

const legacySeed = "migration-history/002_seed_demo_user.sql.original"

func TestLegacySeedChecksum(t *testing.T) {
	raw, err := os.ReadFile("../../" + legacySeed)
	if err != nil {
		t.Fatal(err)
	}
	const original = "50836d0c03bbd7f5ea6d5b7e68f51c27e9d437feaea960ca9d6189caf5080f1e"
	if got := fmt.Sprintf("%x", sha256.Sum256(raw)); got != original {
		t.Fatalf("historical migration 002 changed: %s", got)
	}
}

func TestMySQLLegacyUpgrade(t *testing.T) {
	db := mysqltest.New(t, "../..")
	// 仅在隔离空库中重建已执行过旧 002 的状态。
	db.Apply(t, "migrations/001_create_user_order_tables.sql")
	db.Apply(t, legacySeed)
	if _, err := db.Pool.Exec("UPDATE t_user SET name='Existing' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	db.Apply(t, "migrations/003_check_order_item_quantity.sql")
	if err := store.CheckSchema(t.Context(), openStoreDB(t, db, slog.Default())); err != nil {
		t.Fatal(err)
	}
	var name string
	if err := db.Pool.QueryRow("SELECT name FROM t_user WHERE id=1").Scan(&name); err != nil || name != "Existing" {
		t.Fatalf("user after upgrade=%q err=%v", name, err)
	}
}
