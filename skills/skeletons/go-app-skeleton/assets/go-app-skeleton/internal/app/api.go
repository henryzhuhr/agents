package app

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"time"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra"
	"example.com/gin-layout/internal/server"
	"example.com/gin-layout/internal/server/grpc"
	userhandler "example.com/gin-layout/internal/server/grpc/handler/user"
	"example.com/gin-layout/internal/svc"
)

type App struct {
	httpServer *server.HTTP
	grpcServer *grpcserver.Server
	resources  *infra.Resources
	logger     *slog.Logger
}

const maxAPIServers = 2

func New(ctx context.Context, cfg config.Config, logger *slog.Logger) (_ *App, err error) {
	resources := &infra.Resources{}
	defer func() {
		if err != nil {
			err = errors.Join(err, resources.Close())
		}
	}()
	users, err := openResources(ctx, cfg.Infra, logger, resources)
	if err != nil {
		return nil, err
	}
	svcCtx := &svc.ServiceContext{
		Logger: logger,
		Users:  users,
		Health: resources.Ping,
	}
	httpServer, err := server.NewHTTP(cfg.HTTP.Addr, svcCtx)
	if err != nil {
		return nil, err
	}
	var grpcServer *grpcserver.Server
	if cfg.GRPC.Addr != "" {
		grpcServer = grpcserver.New(cfg.GRPC.Addr, &userhandler.Server{
			Users:  users,
			Logger: logger,
		})
	}
	return &App{
		httpServer: httpServer,
		grpcServer: grpcServer,
		resources:  resources,
		logger:     logger,
	}, nil
}

func (a *App) Run(ctx context.Context) (err error) {
	defer func() {
		if closeErr := a.resources.Close(); closeErr != nil {
			err = errors.Join(err, closeErr)
		}
	}()

	// 两个地址都监听成功后才开始服务，任一绑定失败都会释放已创建的监听器。
	httpListener, err := a.httpServer.Listen()
	if err != nil {
		return err
	}
	defer func() { _ = httpListener.Close() }()

	var grpcListener net.Listener
	if a.grpcServer != nil {
		grpcListener, err = a.grpcServer.Listen()
		if err != nil {
			return err
		}
		defer func() { _ = grpcListener.Close() }()
	}

	stopped := make(chan error, maxAPIServers)
	running := 1
	go func() { stopped <- a.httpServer.Serve(httpListener) }()
	a.logger.Info("API listening", "addr", httpListener.Addr().String())
	if grpcListener != nil {
		running++
		go func() { stopped <- a.grpcServer.Serve(grpcListener) }()
		a.logger.Info("gRPC listening", "addr", grpcListener.Addr().String())
	}

	var serveErr error
	select {
	case serveErr = <-stopped:
		running--
	case <-ctx.Done():
	}
	shutdownErr := a.shutdown()
	for range running {
		serveErr = errors.Join(serveErr, <-stopped)
	}
	return errors.Join(serveErr, shutdownErr)
}

const shutdownTimeout = 15 * time.Second

func (a *App) shutdown() error {
	a.logger.Info("shutting down API servers")
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	var grpcStopped chan error
	if a.grpcServer != nil {
		grpcStopped = make(chan error, 1)
		go func() { grpcStopped <- a.grpcServer.Shutdown(ctx) }()
	}

	shutdownErr := a.httpServer.Shutdown(ctx)
	if grpcStopped != nil {
		shutdownErr = errors.Join(shutdownErr, <-grpcStopped)
	}
	a.logger.Info("API servers stopped")
	return shutdownErr
}
