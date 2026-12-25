package user

import (
	"context"
	"errors"
	"testing"
	"testing/synctest"
	"time"

	"example.com/gin-layout/internal/model"
)

type waitingStore struct{}

func (waitingStore) GetByID(ctx context.Context, _ uint64) (model.User, error) {
	<-ctx.Done()
	return model.User{}, ctx.Err()
}

func TestProfileBudget(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		for _, budget := range []time.Duration{0, time.Second, 10 * time.Second} {
			ctx, cancel := context.WithTimeout(t.Context(), budget)
			start := time.Now()
			_, err := NewProfileService(ctx, waitingStore{}).Get(1)
			cancel()
			if !errors.Is(err, context.DeadlineExceeded) || time.Since(start) != min(budget, 3*time.Second) {
				t.Fatal(budget, err, time.Since(start))
			}
		}
	})
}
