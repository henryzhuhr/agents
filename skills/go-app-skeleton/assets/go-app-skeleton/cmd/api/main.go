package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"

	"example.com/gin-layout/internal/app"
	"example.com/gin-layout/internal/config"
	logpkg "example.com/gin-layout/pkg/logger"
	"example.com/gin-layout/pkg/logger/adapter"
)

func main() {
	os.Exit(start())
}

// start owns logger cleanup; deferred flush runs before main calls os.Exit.
func start() int {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("API stopped", "error", err)
		return 1
	}
	logger, closeLogger, err := logpkg.New(logpkg.Config{
		Level: slog.Level(cfg.LogLevel), AddSource: true,
	})
	if err != nil {
		slog.Error("initialize logger", "error", err)
		return 1
	}
	defer func() {
		if err := closeLogger(); err != nil {
			slog.New(slog.NewTextHandler(os.Stderr, nil)).Error("flush logger", "error", err)
		}
	}()
	slog.SetDefault(logger)
	// Gin exposes process-global diagnostic hooks. Install them explicitly
	// once at startup, before constructing engines or starting goroutines.
	ginLog := adapter.NewGin(logger)
	gin.DebugPrintFunc = ginLog.DebugPrint
	gin.DebugPrintRouteFunc = ginLog.DebugPrintRoute
	gin.DefaultWriter = ginLog.Writer()
	gin.DefaultErrorWriter = ginLog.ErrorWriter()
	if err := run(cfg, logger); err != nil {
		logger.Error("API stopped", "error", err)
		return 1
	}
	return 0
}

func run(cfg config.Config, logger *slog.Logger) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	api, err := app.New(ctx, cfg, logger)
	if err != nil {
		return err
	}
	return api.Run(ctx)
}
