package router

import (
	"github.com/gin-gonic/gin"

	userhandler "example.com/gin-layout/internal/server/http/handler/user"
	"example.com/gin-layout/internal/svc"
)

func registerUserRoutes(api *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	users := api.Group("/users")
	users.GET("/:id", userhandler.NewProfileHandler(svcCtx))
}
