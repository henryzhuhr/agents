package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/slogtest"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"
)

func TestSlogContract(t *testing.T) {
	var buf bytes.Buffer
	cfg := zap.NewProductionEncoderConfig()
	cfg.TimeKey, cfg.LevelKey, cfg.MessageKey = slog.TimeKey, slog.LevelKey, slog.MessageKey
	core := zapcore.NewCore(zapcore.NewJSONEncoder(cfg), zapcore.AddSync(&buf), zapcore.DebugLevel)
	err := slogtest.TestHandler(NewZap(core, Options{}), func() []map[string]any {
		lines := bytes.Split(bytes.TrimSpace(buf.Bytes()), []byte("\n"))
		results := make([]map[string]any, 0, len(lines))
		for _, line := range lines {
			var result map[string]any
			if err := json.Unmarshal(line, &result); err != nil {
				t.Fatal(err)
			}
			results = append(results, result)
		}
		return results
	})
	if err != nil {
		t.Fatal(err)
	}
}

type logValue struct{ calls *atomic.Int32 }

func (v logValue) LogValue() slog.Value {
	v.calls.Add(1)
	return slog.StringValue("resolved")
}

func TestCallerLevelContextAndBoundValues(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	var level slog.LevelVar
	var calls atomic.Int32
	stack := slog.LevelError
	h := NewZap(core, Options{Level: &level, AddSource: true, StacktraceLevel: &stack,
		ContextAttrs: func(context.Context) []slog.Attr { return []slog.Attr{slog.String("trace_id", "trace")} },
	})
	log := slog.New(h).With("bound", logValue{&calls}).WithGroup("request")
	log.Debug("hidden")
	level.Set(slog.LevelDebug)
	_, file, line, _ := runtime.Caller(0)
	log.Info("visible", "error", context.Canceled)
	log.Error("failure")
	log.Log(context.Background(), slog.Level(100), "no fatal")
	entries := logs.All()
	if len(entries) != 3 || calls.Load() != 1 {
		t.Fatalf("entries=%d resolutions=%d", len(entries), calls.Load())
	}
	e := entries[0]
	if e.Caller.File != file || e.Caller.Line != line+1 {
		t.Fatalf("caller: %+v", e.Caller)
	}
	if e.ContextMap()["trace_id"] != "trace" || e.ContextMap()["bound"] != "resolved" {
		t.Fatal(e.ContextMap())
	}
	if e.ContextMap()["request"].(map[string]any)["error"] != "context canceled" {
		t.Fatal(e.ContextMap())
	}
	if e.Stack != "" || !strings.Contains(entries[1].Stack, "TestCallerLevelContextAndBoundValues") {
		t.Fatal("stacktrace policy")
	}
	if entries[2].Level != zapcore.ErrorLevel {
		t.Fatal("custom severity must not become fatal")
	}
}

func TestSamplingAndConcurrentDerivation(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	sampled := zapcore.NewSamplerWithOptions(core, time.Second, 1, 0)
	log := slog.New(NewZap(sampled, Options{}))
	for range 10 {
		log.Info("same")
	}
	if logs.Len() != 1 {
		t.Fatalf("sampling bypassed: %d", logs.Len())
	}
	var wg sync.WaitGroup
	for i := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			log.WithGroup("worker").With("id", i).Info("worker", "done", true)
		}()
	}
	wg.Wait()
	// Different messages do not inherit a sibling's bound fields.
	log.Info("parent")
	if len(logs.All()[logs.Len()-1].ContextMap()) != 0 {
		t.Fatal("derived fields leaked")
	}
}

func TestContextStringsAndRecordScopes(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	attrs := []slog.Attr{slog.String("trace_id", "abc")}
	log := slog.New(NewZap(core, Options{
		ContextAttrs: func(context.Context) []slog.Attr { return attrs },
	}))
	log.Info("same", "trace_id", "abc")
	log.WithGroup("child").Info("nested", "trace_id", "abc")
	log.Info("repeated", "key", "one", "key", "two")
	entries := logs.All()
	if len(entries[0].Context) != 1 || len(entries[2].Context) != 3 {
		t.Fatal("changed explicit record fields")
	}
	nested := entries[1].ContextMap()
	if nested["trace_id"] != "abc" || nested["child"].(map[string]any)["trace_id"] != "abc" {
		t.Fatal(nested)
	}
	if attrs[0].Key != "trace_id" {
		t.Fatal("modified extractor output")
	}
}

type failingSink struct{}

func (failingSink) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }

func TestWriteFailureReported(t *testing.T) {
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig()), zapcore.AddSync(failingSink{}), zapcore.InfoLevel)
	h := NewZap(core, Options{})
	var diagnostics bytes.Buffer
	h.errorOutput = zapcore.AddSync(&diagnostics)
	log := slog.New(h).With("component", "test")
	log.Debug("filtered")
	if diagnostics.Len() != 0 {
		t.Fatal("filtered record reached the sink")
	}
	log.Info("visible")
	if !strings.Contains(diagnostics.String(), io.ErrClosedPipe.Error()) {
		t.Fatalf("missing sink failure: %q", diagnostics.String())
	}
}
