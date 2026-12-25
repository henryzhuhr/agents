package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/gin-gonic/gin"

	"example.com/gin-layout/internal/app"
	"example.com/gin-layout/internal/config"
	logpkg "example.com/gin-layout/pkg/logger"
	"example.com/gin-layout/pkg/logger/adapter"
)

const exitUsage = 2

func main() {
	os.Exit(start(os.Args[1:]))
}

// 在加载配置和初始化日志前处理参数，确保帮助命令不依赖配置文件。
func start(args []string) int {
	flags := flag.NewFlagSet("api", flag.ContinueOnError)
	path := flags.String("config", "configs/config.yaml", "path to the YAML configuration file")
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return exitUsage
	}
	if flags.NArg() != 0 || strings.TrimSpace(*path) == "" {
		flags.Usage()
		return exitUsage
	}

	cfg, err := config.Load(*path)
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
