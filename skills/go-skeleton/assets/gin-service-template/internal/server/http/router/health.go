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
	// liveness 与 startup 只表示进程已启动；readyz 才检查数据库依赖。
	engine.GET("/healthz", liveness)
	engine.GET("/livez", liveness)
	engine.GET("/startupz", liveness)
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
