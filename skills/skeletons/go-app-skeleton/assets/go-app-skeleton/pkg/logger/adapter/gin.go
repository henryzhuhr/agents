// Package adapter connects framework logging to the application's slog handler.
package adapter

import (
	"fmt"
	"io"
	"log/slog"
	"strings"
)

// Gin adapts framework diagnostics to slog. It owns no global state or sinks.
// Creating and using adapters does not modify Gin's process-global hooks.
type Gin struct {
	logger *slog.Logger
}

// NewGin returns an independent adapter without installing framework hooks.
func NewGin(logger *slog.Logger) *Gin {
	return &Gin{logger: logger.With("component", "gin")}
}

// DebugPrint adapts Gin's formatted diagnostics to structured log levels.
func (a *Gin) DebugPrint(format string, values ...any) {
	message := strings.TrimSpace(fmt.Sprintf(format, values...))
	switch {
	case strings.HasPrefix(message, "[WARNING]"):
		a.logger.Warn(strings.TrimSpace(strings.TrimPrefix(message, "[WARNING]")))
	case strings.HasPrefix(message, "[ERROR]"):
		a.logger.Error(strings.TrimSpace(strings.TrimPrefix(message, "[ERROR]")))
	default:
		a.logger.Debug(message)
	}
}

// DebugPrintRoute adapts Gin's route registration callback.
func (a *Gin) DebugPrintRoute(method, path, handler string, count int) {
	a.logger.Debug("gin route registered", "method", method, "path", path,
		"handler", handler, "handler_count", count)
}

// Writer returns an io.Writer that forwards framework diagnostics at Debug.
func (a *Gin) Writer() io.Writer {
	return slog.NewLogLogger(a.logger.Handler(), slog.LevelDebug).Writer()
}

// ErrorWriter returns an io.Writer that forwards framework errors at Error.
// Gin's debugPrintError writes to this sink, bypassing its debug callback.
func (a *Gin) ErrorWriter() io.Writer {
	return slog.NewLogLogger(a.logger.Handler(), slog.LevelError).Writer()
}
