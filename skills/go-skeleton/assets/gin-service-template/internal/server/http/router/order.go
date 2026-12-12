package router

import (
	"github.com/gin-gonic/gin"

	orderhandler "example.com/gin-layout/internal/server/http/handler/order"
	"example.com/gin-layout/internal/svc"
)

func registerOrderRoutes(api *gin.RouterGroup, svcCtx *svc.ServiceContext) {
	orders := api.Group("/orders")
	orders.POST("", orderhandler.NewCreateHandler(svcCtx))
}
