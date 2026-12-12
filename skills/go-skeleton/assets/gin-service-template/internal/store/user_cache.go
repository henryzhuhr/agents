package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"

	"example.com/gin-layout/internal/diagnostic"
	"example.com/gin-layout/internal/model"
)

const (
	userCacheTTL       = 5 * time.Minute
	cacheTimeout       = 50 * time.Millisecond
	cacheBudgetDivisor = 4
)

// 缓存操作及其重试共用一个短期限，为回源和响应留出时间。
func cacheContext(ctx context.Context) (context.Context, context.CancelFunc) {
	budget := cacheTimeout
	if deadline, ok := ctx.Deadline(); ok {
		budget = min(budget, time.Until(deadline)/cacheBudgetDivisor)
	}
	return context.WithTimeout(ctx, budget)
}

type cachedUserStore struct {
	next   UserStore
	client redis.UniversalClient
	logger *slog.Logger
}

var _ UserStore = (*cachedUserStore)(nil)

// NewCachedUserStore 用 Redis 包装已有的用户存储，缓存有效期为五分钟。
func NewCachedUserStore(next UserStore, client redis.UniversalClient, logger *slog.Logger) UserStore {
	return &cachedUserStore{
		next:   next,
		client: client,
		logger: logger,
	}
}

// GetByID implements [UserStore.GetByID].
func (s *cachedUserStore) GetByID(ctx context.Context, id uint64) (model.User, error) {
	key := fmt.Sprintf("user:profile:%d", id)
	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}
	readCtx, cancelRead := cacheContext(ctx)
	raw, err := s.client.Get(readCtx, key).Bytes()
	cancelRead()
	if err == nil {
		var user model.User
		if decodeErr := json.Unmarshal(raw, &user); decodeErr == nil && cacheableProfile(user, id) {
			return user, nil
		}
		s.logger.WarnContext(ctx, "invalid user cache entry", "user_id", id)
	}

	if err := ctx.Err(); err != nil {
		return model.User{}, err
	}
	if err != nil && !errors.Is(err, redis.Nil) {
		s.logger.WarnContext(ctx, "read user cache", "user_id", id, "error", diagnostic.Summary(err))
		// Redis 已出现故障，避免回源成功后再次等待同一依赖。
		return s.next.GetByID(ctx, id)
	}
	user, err := s.next.GetByID(ctx, id)
	if err != nil {
		return model.User{}, err
	}
	if !cacheableProfile(user, id) {
		return user, nil
	}
	raw, err = json.Marshal(user)
	if err != nil {
		s.logger.WarnContext(ctx, "encode user cache", "user_id", id, "error", diagnostic.Summary(err))
		return user, nil
	}
	writeCtx, cancelWrite := cacheContext(ctx)
	defer cancelWrite()
	if err := s.client.Set(writeCtx, key, raw, userCacheTTL).Err(); err != nil {
		s.logger.WarnContext(ctx, "write user cache", "user_id", id, "error", diagnostic.Summary(err))
	}
	return user, nil
}

// 缓存只接受与查询匹配且姓名完整的资料，数据库返回值仍按原样交给调用方。
func cacheableProfile(user model.User, id uint64) bool {
	return id != 0 && user.ID == id && strings.TrimSpace(user.Name) != ""
}
