package server

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"example.com/gin-layout/internal/diagnostic"
	"example.com/gin-layout/internal/server/http/router"
	"example.com/gin-layout/internal/svc"
)

type HTTP struct {
	server *http.Server
}

const (
	httpReadHeaderTimeout = 5 * time.Second
	httpReadTimeout       = 10 * time.Second
	// 写入时限从读完请求头开始计时，为处理和回包留出时间。
	httpWriteTimeout = httpReadTimeout + 5*time.Second
	httpIdleTimeout  = 60 * time.Second
)

func NewHTTP(addr string, svcCtx *svc.ServiceContext) (*HTTP, error) {
	engine, err := router.New(svcCtx)
	if err != nil {
		return nil, fmt.Errorf("create router: %w", err)
	}
	return &HTTP{server: &http.Server{
		Addr:              addr,
		Handler:           engine,
		ReadHeaderTimeout: httpReadHeaderTimeout,
		ReadTimeout:       httpReadTimeout,
		WriteTimeout:      httpWriteTimeout,
		IdleTimeout:       httpIdleTimeout,
	}}, nil
}

func (s *HTTP) Listen() (net.Listener, error) {
	listener, err := net.Listen("tcp", s.server.Addr)
	if err != nil {
		return nil, diagnostic.Wrap("listen HTTP", diagnostic.Summary(err), err)
	}
	return listener, nil
}

func (s *HTTP) Serve(listener net.Listener) error {
	if err := s.server.Serve(listener); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	return nil
}

func (s *HTTP) Shutdown(ctx context.Context) error {
	if err := s.server.Shutdown(ctx); err != nil {
		_ = s.server.Close()
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}
	return nil
}
