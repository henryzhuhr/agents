package logger

import (
	"fmt"
	"log/slog"
	"os"
	"sync"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"example.com/gin-layout/pkg/logger/handler"
)

// New creates the logger without changing slog.Default. Close flushes and closes
// owned files; call it after all logging goroutines stop, including on failure.
// Level may be a *slog.LevelVar for dynamic control shared by derived loggers.
func New(cfg Config) (*slog.Logger, func() error, error) {
	encCfg := zap.NewProductionEncoderConfig()
	encCfg.TimeKey = slog.TimeKey
	encCfg.MessageKey = slog.MessageKey
	encCfg.LevelKey = slog.LevelKey
	encCfg.CallerKey = slog.SourceKey
	encCfg.EncodeTime = zapcore.RFC3339NanoTimeEncoder
	encCfg.EncodeDuration = zapcore.StringDurationEncoder
	var encoder zapcore.Encoder
	switch cfg.Encoding {
	case "", "json":
		encoder = zapcore.NewJSONEncoder(encCfg)
	case "console":
		encoder = zapcore.NewConsoleEncoder(encCfg)
	default:
		return nil, nil, fmt.Errorf("logger: unsupported encoding %q", cfg.Encoding)
	}
	if cfg.Sampling != nil && (cfg.Sampling.Interval <= 0 || cfg.Sampling.Initial < 0 || cfg.Sampling.Thereafter < 0) {
		return nil, nil, fmt.Errorf("logger: invalid sampling configuration")
	}
	paths := cfg.OutputPaths
	if len(paths) == 0 {
		paths = []string{"stderr"}
	}
	var sinks []zapcore.WriteSyncer
	var closers []func()
	for _, path := range paths {
		switch path {
		case "stdout":
			sinks = append(sinks, zapcore.Lock(streamWriter{os.Stdout}))
		case "stderr":
			sinks = append(sinks, zapcore.Lock(streamWriter{os.Stderr}))
		default:
			sink, closeSink, err := zap.Open(path)
			if err != nil {
				for _, closeSink := range closers {
					closeSink()
				}
				return nil, nil, fmt.Errorf("logger: open output: %w", err)
			}
			sinks = append(sinks, sink)
			closers = append(closers, closeSink)
		}
	}
	core := zapcore.NewCore(encoder, zapcore.NewMultiWriteSyncer(sinks...), zap.LevelEnablerFunc(func(zapcore.Level) bool { return true }))
	if cfg.Sampling != nil {
		s := cfg.Sampling
		core = zapcore.NewSamplerWithOptions(core, s.Interval, s.Initial, s.Thereafter)
	}
	level := cfg.Level
	if level == nil {
		level = slog.LevelInfo
	}
	extract := cfg.ContextAttrs
	if extract == nil {
		extract = ContextAttrs
	}
	log := slog.New(handler.NewZap(core, handler.Options{Level: level, AddSource: cfg.AddSource, StacktraceLevel: cfg.StacktraceLevel, ContextAttrs: extract}))
	var once sync.Once
	var closeErr error
	closeLogger := func() error {
		once.Do(func() {
			closeErr = core.Sync()
			for _, closeSink := range closers {
				closeSink()
			}
		})
		return closeErr
	}
	return log, closeLogger, nil
}

// Standard streams are unbuffered and process-owned; fsync is unsupported on
// many terminals/pipes. File sinks still propagate real Sync failures.
type streamWriter struct{ file *os.File }

func (w streamWriter) Write(p []byte) (int, error) { return w.file.Write(p) }
func (w streamWriter) Sync() error                 { return nil }
