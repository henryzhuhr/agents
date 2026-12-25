package app

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"

	"example.com/gin-layout/internal/config"
	"example.com/gin-layout/internal/infra/cache"
)

// 指定真实集群时，额外核对最终传给 go-redis 的刷新间隔。
func TestAPIClusterReloadInterval(t *testing.T) {
	addr := os.Getenv("REDIS_TEST_CLUSTER_ADDR")
	for _, tc := range []struct {
		value string
		want  time.Duration
	}{{"", 0}, {"0s", 0}, {"2500ms", 2500 * time.Millisecond}, {"-1s", -1}, {"invalid", -1}} {
		data := "infra:\n  redis:\n    mode: cluster\n    addrs: ['localhost:7000']\n"
		if tc.value != "" {
			data += "    cluster_state_reload_interval: " + tc.value + "\n"
		}
		path := filepath.Join(t.TempDir(), "config.yaml")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		cfg, err := config.Load(path)
		if tc.want < 0 {
			if err == nil {
				t.Errorf("accepted interval %q", tc.value)
			}
			continue
		}
		if err != nil {
			t.Fatal(err)
		}
		opts := apiRedisConfig(*cfg.Infra.Redis)
		if opts.ClusterStateReloadInterval != tc.want {
			t.Fatalf("%q: got %v", tc.value, opts.ClusterStateReloadInterval)
		}
		if addr == "" {
			continue
		}
		opts.Addrs = []string{addr}
		resource, err := cache.NewRedis(t.Context(), opts, slog.Default())
		if err != nil {
			t.Fatal(err)
		}
		got := resource.Client().(*redis.ClusterClient).Options().ClusterStateReloadInterval
		if err := resource.Close(); err != nil {
			t.Fatal(err)
		}
		want := tc.want
		if want == 0 {
			want = time.Second
		}
		if got != want {
			t.Fatalf("%q: got %v, want %v", tc.value, got, want)
		}
	}
}
