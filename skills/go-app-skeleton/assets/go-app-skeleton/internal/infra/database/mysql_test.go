package database

import (
	"bytes"
	"errors"
	"log/slog"
	"strings"
	"testing"
	"time"

	gormlogger "gorm.io/gorm/logger"
)

func TestMySQLConfigBounds(t *testing.T) {
	base := MySQLConfig{Host: "localhost", User: "test", Database: "test"}
	for _, change := range []func(*MySQLConfig){
		func(c *MySQLConfig) { c.Port = -1 },
		func(c *MySQLConfig) { c.Port = 65536 },
		func(c *MySQLConfig) { c.Pool.MaxOpenConns = -1 },
		func(c *MySQLConfig) { c.Pool.MaxIdleConns = -1 },
		func(c *MySQLConfig) { c.Pool.PingTimeout = -time.Second },
		func(c *MySQLConfig) { c.Pool.ConnMaxLifetime = -time.Second },
	} {
		cfg := base
		change(&cfg)
		if err := cfg.validate(); err == nil {
			t.Errorf("invalid config accepted: port=%d pool=%+v", cfg.Port, cfg.Pool)
		}
	}
	if err := base.validate(); err != nil {
		t.Fatal(err)
	}
	base.applyDefaults()
	if base.Port != mysqlDefaultPort || base.Pool.MaxOpenConns != defaultMaxOpenConns || base.Pool.PingTimeout != defaultPingTimeout {
		t.Fatal("zero defaults changed")
	}
}

func TestQueryDiagnostics(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	query := NewQueryLogger(log)
	trace := func() (string, int64) { return "SELECT private-marker", 1 }
	failure := errors.New("private-marker")
	query.LogMode(gormlogger.Silent).Trace(t.Context(), time.Now(), trace, failure)
	query.Trace(t.Context(), time.Now(), trace, gormlogger.ErrRecordNotFound)
	if buf.Len() != 0 {
		t.Fatal(buf.String())
	}
	query.Trace(t.Context(), time.Now().Add(-time.Second), trace, failure)
	query.Trace(t.Context(), time.Now().Add(-time.Second), trace, nil)
	got := buf.String()
	if strings.Contains(got, "private-marker") || strings.Contains(got, "ERROR") ||
		strings.Count(got, `"level":"DEBUG"`) != 1 || strings.Count(got, `"level":"WARN"`) != 1 {
		t.Fatalf("unexpected query diagnostics: %s", got)
	}
}

func TestMySQLDriverTimeouts(t *testing.T) {
	cfg := MySQLConfig{Host: "127.0.0.1", User: "test", Database: "test"}
	cfg.applyDefaults()
	got, err := cfg.driverConfig()
	if err != nil || got.Timeout <= 0 || got.ReadTimeout <= 0 || got.WriteTimeout <= 0 {
		t.Fatal("missing finite driver timeouts", err)
	}
	cfg.Params = map[string]string{"timeout": "1s", "readTimeout": "7s", "writeTimeout": "4s"}
	got, err = cfg.driverConfig()
	if err != nil || got.Timeout != time.Second || got.ReadTimeout != 7*time.Second || got.WriteTimeout != 4*time.Second {
		t.Fatal("driver timeouts not preserved", err)
	}
	cfg.Params["readTimeout"] = "-1s"
	if _, err := cfg.driverConfig(); err == nil {
		t.Fatal("negative timeout accepted")
	}
}
