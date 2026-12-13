package cache

import (
	"log/slog"
	"strings"
	"testing"
)

func TestNegativeDatabaseRejectedBeforeDial(t *testing.T) {
	for _, suffix := range []string{"/-1", "/0?db=-2"} {
		cfg := RedisConfig{URL: "redis://:private-marker@127.0.0.1:1" + suffix}
		client, err := NewRedis(t.Context(), cfg, slog.Default())
		if client != nil || err == nil || !strings.Contains(err.Error(), "infra.redis.url") || strings.Contains(err.Error(), "private-marker") {
			t.Fatalf("%s: %v", suffix, err)
		}
	}
}
