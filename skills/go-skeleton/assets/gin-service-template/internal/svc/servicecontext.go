package svc

import (
	"context"
	"log/slog"

	"gorm.io/gorm"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/store"
)

// ServiceContext 保存应用启动时装配、由各请求共享的依赖。
// 请求级状态不放入该结构，而是通过函数参数或请求上下文传递。
// Config 是只读数据，不是行为依赖；Service 只读取自己负责的配置段。
type ServiceContext struct {
	// Logger 是启动时创建的共享结构化日志器；记录请求日志时使用当前请求的上下文。
	Logger *slog.Logger

	// Config 保存应用运行配置，启动后只读；Service 按需读取自己负责的配置段。
	Config config.Config

	// Store 汇集各业务 Service 使用的仓储接口。
	Store Stores

	// Health 提供就绪检查能力，供 /readyz 等探针使用。
	Health func(context.Context) error
}

// Stores 汇集业务 Service 使用的存储接口。
type Stores struct {
	User  store.UserStore
	Order store.OrderStore
}

// NewServiceContext 使用启动时创建的日志器、配置、数据库连接和健康检查装配共享依赖。
func NewServiceContext(logger *slog.Logger, cfg config.Config, db *gorm.DB, health func(context.Context) error) *ServiceContext {
	return &ServiceContext{
		Logger: logger,
		Config: cfg,
		Store: Stores{
			User:  store.NewUserStore(db),
			Order: store.NewOrderStore(db),
		},
		Health: health,
	}
}
