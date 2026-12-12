package store

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"example.com/gin-layout/internal/model"
)

type slowCache struct {
	redis.UniversalClient
	slowRead bool
	writes   int
}

func (c *slowCache) Get(ctx context.Context, _ string) *redis.StringCmd {
	if c.slowRead {
		<-ctx.Done()
		return redis.NewStringResult("", ctx.Err())
	}
	return redis.NewStringResult("", redis.Nil)
}

func (c *slowCache) Set(ctx context.Context, _ string, _ any, _ time.Duration) *redis.StatusCmd {
	c.writes++
	<-ctx.Done()
	return redis.NewStatusResult("", ctx.Err())
}

type lookupFunc func(context.Context, uint64) (model.User, error)

func (f lookupFunc) GetByID(ctx context.Context, id uint64) (model.User, error) {
	return f(ctx, id)
}

func TestCacheTimeoutPreservesDatabaseResult(t *testing.T) {
	for _, tc := range []struct {
		name     string
		slowRead bool
		writes   int
	}{{"read timeout", true, 0}, {"write timeout", false, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			parent, cancel := context.WithTimeout(t.Context(), time.Second)
			defer cancel()
			cache := &slowCache{slowRead: tc.slowRead}
			db := lookupFunc(func(ctx context.Context, id uint64) (model.User, error) {
				if ctx != parent || ctx.Err() != nil {
					t.Fatal("fallback lost original request context")
				}
				return model.User{ID: id, Name: "Alice"}, nil
			})
			users := NewCachedUserStore(db, cache, slog.New(slog.DiscardHandler))
			user, err := users.GetByID(parent, 1)
			if err != nil || user.Name != "Alice" || parent.Err() != nil || cache.writes != tc.writes {
				t.Fatalf("user=%v err=%v parent=%v writes=%d", user, err, parent.Err(), cache.writes)
			}
		})
	}
}

func TestCacheReservesShortRequestBudget(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 100*time.Millisecond)
	defer cancel()
	child, stop := cacheContext(ctx)
	defer stop()
	deadline, _ := ctx.Deadline()
	cacheDeadline, ok := child.Deadline()
	if !ok || deadline.Sub(cacheDeadline) < 60*time.Millisecond {
		t.Fatal("no fallback budget")
	}
	cancel()
	users := NewCachedUserStore(nil, nil, slog.New(slog.DiscardHandler))
	if _, err := users.GetByID(ctx, 1); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

type profileCache struct {
	redis.UniversalClient
	raw    string
	writes int
}

func (c *profileCache) Get(context.Context, string) *redis.StringCmd {
	return redis.NewStringResult(c.raw, nil)
}

func (c *profileCache) Set(_ context.Context, _ string, value any, _ time.Duration) *redis.StatusCmd {
	c.raw = string(value.([]byte))
	c.writes++
	return redis.NewStatusResult("OK", nil)
}

func TestCachedProfileCompleteness(t *testing.T) {
	for _, tc := range []struct {
		name, raw string
		wantReads int
	}{
		{"complete", `{"ID":1,"Name":"Alice"}`, 0},
		{"missing name", `{"ID":1}`, 1},
		{"null name", `{"id":1,"name":null}`, 1},
		{"empty name", `{"ID":1,"Name":""}`, 1},
		{"blank name", `{"ID":1,"Name":"  "}`, 1},
		{"wrong user", `{"ID":2,"Name":"Bob"}`, 1},
		{"malformed", `{"ID":1`, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cache := &profileCache{raw: tc.raw}
			reads := 0
			want := model.User{ID: 1, Name: "Alice"}
			db := lookupFunc(func(context.Context, uint64) (model.User, error) {
				reads++
				return want, nil
			})
			users := NewCachedUserStore(db, cache, slog.New(slog.DiscardHandler))
			for range 2 {
				got, err := users.GetByID(t.Context(), 1)
				if err != nil || got != want {
					t.Fatalf("got %+v err=%v", got, err)
				}
			}
			if reads != tc.wantReads || cache.writes != tc.wantReads {
				t.Fatalf("database reads=%d cache writes=%d", reads, cache.writes)
			}
		})
	}
}

func TestInvalidProfileDoesNotMaskDatabaseResult(t *testing.T) {
	for _, wantErr := range []error{nil, model.ErrUserNotFound} {
		cache := &profileCache{raw: `{"ID":1}`}
		want := model.User{ID: 1}
		if wantErr != nil {
			want = model.User{}
		}
		db := lookupFunc(func(context.Context, uint64) (model.User, error) { return want, wantErr })
		got, err := NewCachedUserStore(db, cache, slog.New(slog.DiscardHandler)).GetByID(t.Context(), 1)
		if got != want || !errors.Is(err, wantErr) || cache.writes != 0 {
			t.Fatalf("got %+v err=%v writes=%d", got, err, cache.writes)
		}
	}
}
