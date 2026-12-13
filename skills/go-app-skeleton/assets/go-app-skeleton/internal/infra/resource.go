// Package infra 定义外部基础设施客户端的生命周期约定。
// 各子包负责初始化具体客户端，并提供各自的连接参数与默认值。
package infra

import "context"

// Resource 持有已初始化的外部客户端。装配方持有并关闭资源，下游复用 Client 返回的客户端。
type Resource[T any] interface {
	// Client 返回由资源持有方装配的共享客户端，使用方应在资源关闭前完成操作。
	Client() T
	// Close 释放客户端及其连接，由资源持有方调用。
	Close() error
	// Ping 检查资源是否已关闭，以及依赖是否可用，并遵守调用方的超时和取消。
	// 资源已关闭时返回错误。资源仍打开且不支持远端探测时，返回 nil。
	Ping(ctx context.Context) error
}
