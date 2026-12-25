// Package memory 为 HTTP 和 gRPC 示例提供只读数据。
package memory

import (
	"context"

	"example.com/gin-layout/internal/model"
)

// Users 在服务启动前填充，运行期间只读。
type Users map[uint64]model.User

// DemoUsers 为每个实例创建独立的示例数据。
func DemoUsers() Users {
	return Users{1: {ID: 1, Name: "Alice"}}
}

// GetByID implements [example.com/gin-layout/internal/service/user.Reader.GetByID].
func (u Users) GetByID(ctx context.Context, id uint64) (model.User, error) {
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}
	user, ok := u[id]
	if !ok {
		return model.User{}, model.ErrUserNotFound
	}
	return user, nil
}
