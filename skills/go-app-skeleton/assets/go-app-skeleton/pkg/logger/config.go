// Package logger configures a shared slog.Logger. Business code uses log/slog.
package logger

import (
	"context"
	"log/slog"
	"time"
)

// Config selects the zap backend's encoding, sinks and slog policies.
// Zero values use JSON on stderr at Info, without caller or stack traces.
type Config struct {
	Level           slog.Leveler
	Encoding        string   // json or console
	OutputPaths     []string // stdout, stderr, or file paths; files are caller-managed for rotation
	AddSource       bool
	StacktraceLevel *slog.Level
	Sampling        *SamplingConfig // nil disables sampling
	ContextAttrs    func(context.Context) []slog.Attr
}

type SamplingConfig struct {
	Interval   time.Duration
	Initial    int
	Thereafter int // zero drops all matching entries after Initial in each interval
}
