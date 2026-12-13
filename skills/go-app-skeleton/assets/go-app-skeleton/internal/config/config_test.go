package config

import (
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func loadYAML(t *testing.T, content string) (Config, error) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("CONFIG_FILE", path)
	return Load()
}

func TestSingleDocument(t *testing.T) {
	const first = "http:\n  addr: 127.0.0.1:8081\n"
	for _, tail := range []string{"---\nlog_level: warn", "---\nunknown: true", "---\n", "---\nbad: [", "unknown: true"} {
		if _, err := loadYAML(t, first+tail); err == nil {
			t.Errorf("accepted unexpected trailing YAML %q", tail)
		}
	}
	cfg, err := loadYAML(t, first+"...\n# comments are allowed\n")
	if err != nil || cfg.HTTP.Addr != "127.0.0.1:8081" {
		t.Fatalf("valid document: addr=%q err=%v", cfg.HTTP.Addr, err)
	}
}

func TestExampleConfig(t *testing.T) {
	t.Setenv("CONFIG_FILE", "../../configs/config.example.yaml")
	cfg, err := Load()
	if err != nil || cfg.Infra != (InfraConfig{}) || cfg.HTTP.Addr == "" || cfg.GRPC.Addr != "" {
		t.Fatalf("example config failed validation: %v", err)
	}
}

func TestLogLevels(t *testing.T) {
	for raw, want := range map[string]slog.Level{
		"debug": slog.LevelDebug, "Info": slog.LevelInfo, "WARN": slog.LevelWarn,
		"error": slog.LevelError, "''": slog.LevelInfo,
	} {
		cfg, err := loadYAML(t, "log_level: "+raw)
		if err != nil || slog.Level(cfg.LogLevel) != want {
			t.Errorf("log_level %q: got %v, %v", raw, cfg.LogLevel, err)
		}
	}
	for _, raw := range []string{"ERROR+1", "debug-1", "INFO+4", "warning", "9"} {
		if _, err := loadYAML(t, "log_level: "+raw); err == nil {
			t.Errorf("accepted log_level %q", raw)
		}
	}
}

func TestDurationDefaults(t *testing.T) {
	for _, value := range []string{"-1s", "invalid"} {
		if _, err := loadYAML(t, "infra:\n  mysql:\n    pool:\n      ping_timeout: "+value); err == nil {
			t.Errorf("accepted invalid timeout %s", value)
		}
	}
	cfg, err := loadYAML(t, "infra:\n  redis:\n    ping_timeout: 0s")
	if err != nil || cfg.Infra.Redis == nil || cfg.Infra.Redis.PingTimeout != 0 {
		t.Fatalf("zero should request the default timeout: %v", err)
	}
}

func TestConfigErrorsHideValues(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{"infra:\n  mysql:\n    port: secret", "line 3"},
		{"infra:\n  redis:\n    ping_timeout: secret", "line 3"},
		{"infra:\n  secret: true", "line 2"},
		{"log_level: secret", "log_level"},
		{"http:\n  addr: secret", "http.addr"},
		{"grpc:\n  addr: secret", "grpc.addr"},
		{"http: {}\n---\nsecret: [", "trailing config"},
	} {
		_, err := loadYAML(t, tc.input)
		if err == nil || strings.Contains(err.Error(), "secret") || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("expected redacted error with %q, got %v", tc.want, err)
		}
	}
}
