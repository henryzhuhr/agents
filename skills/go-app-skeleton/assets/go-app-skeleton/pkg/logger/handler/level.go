package handler

import (
	"log/slog"

	"go.uber.org/zap/zapcore"
)

// zapLevel maps custom slog levels to the nearest lower standard severity.
// Levels above Error remain Error: logging must never trigger zap Panic/Fatal.
func zapLevel(level slog.Level) zapcore.Level {
	switch {
	case level < slog.LevelInfo:
		return zapcore.DebugLevel
	case level < slog.LevelWarn:
		return zapcore.InfoLevel
	case level < slog.LevelError:
		return zapcore.WarnLevel
	default:
		return zapcore.ErrorLevel
	}
}
