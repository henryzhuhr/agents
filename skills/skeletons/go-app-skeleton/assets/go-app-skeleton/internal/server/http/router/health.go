package router

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"example.com/gin-layout/internal/diagnostic"
	"example.com/gin-layout/internal/svc"
	middleware "example.com/gin-layout/pkg/middleware/gin"
)

const readinessTimeout = 2 * time.Second

func registerHealthRoutes(engine *gin.Engine, svcCtx *svc.ServiceContext) {
	liveness := func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	}
	// 没有外部依赖时，进程能响应请求就已就绪。
	engine.GET("/healthz", liveness)
	engine.GET("/livez", liveness)
	engine.GET("/startupz", liveness)
	if svcCtx.Health == nil {
		engine.GET("/readyz", liveness)
		return
	}
	engine.GET("/readyz", func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), readinessTimeout)
		defer cancel()
		if err := svcCtx.Health(ctx); err != nil {
			svcCtx.Logger.ErrorContext(c.Request.Context(), "readiness check failed",
				"request_id", middleware.RequestIDFromGin(c),
				"method", c.Request.Method,
				"path", c.FullPath(),
				"status", http.StatusServiceUnavailable,
				"error", diagnostic.Summary(err),
			)
			c.JSON(http.StatusServiceUnavailable, gin.H{"status": "not ready"})
			return
		}
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
}
