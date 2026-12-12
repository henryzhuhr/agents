package logger

import (
	"context"
	"encoding/json"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestFileLifecycleAndContext(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.log")
	var level slog.LevelVar
	log, closeLog, err := New(Config{Level: &level, OutputPaths: []string{path}, AddSource: true})
	if err != nil {
		t.Fatal(err)
	}
	ctx := WithContextAttrs(context.Background(), slog.String("trace_id", "abc"))
	attrs := ContextAttrs(ctx)
	attrs[0] = slog.String("trace_id", "mutated")
	log.Debug("hidden")
	level.Set(slog.LevelDebug)
	log.DebugContext(ctx, "visible", "count", 2)
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	if err := closeLog(); err != nil {
		t.Fatal(err)
	}
	// path is a test-owned file beneath t.TempDir().
	raw, err := os.ReadFile(path) // #nosec G304
	if err != nil {
		t.Fatal(err)
	}
	var record map[string]any
	if err := json.Unmarshal(raw, &record); err != nil {
		t.Fatal(err)
	}
	if record["msg"] != "visible" || record["trace_id"] != "abc" || record["source"] == nil {
		t.Fatal(record)
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, cfg := range []Config{
		{Encoding: "xml"},
		{Sampling: &SamplingConfig{Interval: time.Second, Initial: -1}},
		{Sampling: &SamplingConfig{}},
		{OutputPaths: []string{filepath.Join(t.TempDir(), "missing", "app.log")}},
	} {
		if _, closeLog, err := New(cfg); err == nil {
			if err := closeLog(); err != nil {
				t.Fatal(err)
			}
			t.Fatal("expected invalid config")
		}
	}
}
