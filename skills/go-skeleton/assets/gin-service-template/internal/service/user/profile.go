package user

import (
	"context"
	"errors"
	"time"

	"example.com/gin-layout/internal/model"
)

var ErrInvalidID = errors.New("invalid user ID")

// Reader 是用户资料查询依赖的读取能力。实现由进程装配时提供。
type Reader interface {
	// GetByID 查找用户，未找到时返回 model.ErrUserNotFound，遵守 ctx 的期限和取消。
	GetByID(ctx context.Context, id uint64) (model.User, error)
}

type ProfileService struct {
	ctx   context.Context
	users Reader
}

func NewProfileService(ctx context.Context, users Reader) *ProfileService {
	return &ProfileService{ctx: ctx, users: users}
}

func (s *ProfileService) Get(id uint64) (model.User, error) {
	if id == 0 {
		return model.User{}, ErrInvalidID
	}
	const queryTimeout = 3 * time.Second
	ctx, cancel := context.WithTimeout(s.ctx, queryTimeout)
	defer cancel()
	return s.users.GetByID(ctx, id)
}
