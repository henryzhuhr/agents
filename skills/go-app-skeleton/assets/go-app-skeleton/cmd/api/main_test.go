package main

import (
	"bytes"
	"context"
	"flag"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"gopkg.in/yaml.v3"

	"example.com/gin-layout/internal/config"
	pb "example.com/gin-layout/pkg/grpc/user/v1"
)

// 使用当前测试二进制的独立进程执行真实入口，避免污染父进程的 Gin 和 slog 全局状态。
func apiCommand(t *testing.T, ctx context.Context, data []byte, args ...string) *exec.Cmd {
	t.Helper()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAPIProcess$", "--", "run-api") // #nosec G204 -- 只启动 os.Executable 返回的当前测试程序。
	cmd.Dir = t.TempDir()
	cmd.Args = append(cmd.Args, args...)
	// 旧路径变量和独立 gRPC 入口的地址都不应影响 API。
	cmd.Env = append(os.Environ(), "GIN_MODE=release", "CONFIG_FILE=ignored.yaml", "GRPC_ADDR=invalid")
	path := filepath.Join(cmd.Dir, "configs", "config.yaml")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	return cmd
}

func TestAPIArguments(t *testing.T) {
	t.Chdir(t.TempDir())
	if code := start([]string{"-h"}); code != 0 {
		t.Fatalf("help without a config exited with %d", code)
	}
	for _, args := range [][]string{{"-config"}, {"-config="}, {"-unknown"}, {"extra.yaml"}} {
		if code := start(args); code != exitUsage {
			t.Errorf("start(%q) exited with %d", args, code)
		}
	}
}

func TestMissingExplicitConfig(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := apiCommand(t, ctx, []byte("http: {}"), "-config", "missing.yaml")
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 || !bytes.Contains(out, []byte("missing.yaml")) {
		t.Fatalf("expected missing file error, got %v: %s", err, out)
	}
}

func expectStartupFailure(t *testing.T, data []byte, want string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	cmd := apiCommand(t, ctx, data)
	out, err := cmd.CombinedOutput()
	if err == nil || cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != 1 ||
		!bytes.Contains(out, []byte("API stopped")) || !bytes.Contains(out, []byte(want)) || bytes.Contains(out, []byte("private-marker")) {
		t.Fatalf("startup err=%v output=%s", err, out)
	}
}

func TestInvalidStartupConfiguration(t *testing.T) {
	expectStartupFailure(t, []byte("infra:\n  mysql:\n    pool:\n      ping_timeout: private-marker"), "line 4")
	expectStartupFailure(t, []byte("infra:\n  mysql:\n    port: private-marker"), "line 3")
	expectStartupFailure(t, []byte("http:\n  addr: private-marker"), "http.addr")
	expectStartupFailure(t, []byte("http:\n  addr: 'private-marker invalid:8080'"), "http.addr")
	expectStartupFailure(t, []byte("grpc:\n  addr: 'private-marker invalid:9090'"), "grpc.addr")
	expectStartupFailure(t, []byte("infra:\n  kafka:\n    brokers: ['user:private-marker@localhost:9092']"), "infra.kafka.brokers")
	expectStartupFailure(t, []byte("infra:\n  kafka:\n    brokers: ['localhost:private-marker']"), "create kafka client")
	expectStartupFailure(t, []byte("infra:\n  redis:\n    mode: sentinel\n    master_name: main\n    addrs: ['private-marker@localhost:26379']"), "infra.redis.addrs")
	for _, option := range []string{"max_retries=-2", "read_timeout=-1s", "pool_size=-1"} {
		expectStartupFailure(t, []byte("infra:\n  redis:\n    url: redis://:private-marker@127.0.0.1:1/0?"+option), "infra.redis.url")
	}
	expectStartupFailure(t, []byte("log_level: ERROR+1"), "log_level")
	expectStartupFailure(t, []byte("log_level: info\n---\nlog_level: debug"), "single YAML document")
	expectStartupFailure(t, []byte(`infra:
  mysql:
    host: localhost
    user: test
    database: test
    params:
      timeout: private-marker`), "parse mysql connection options")
}

func localAddresses(t *testing.T) (string, string) {
	t.Helper()
	bind := func() net.Listener {
		t.Helper()
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			t.Fatal(err)
		}
		return l
	}
	httpListener := bind()
	defer func() { _ = httpListener.Close() }()
	grpcListener := bind()
	defer func() { _ = grpcListener.Close() }()
	return httpListener.Addr().String(), grpcListener.Addr().String()
}

func waitFor(t *testing.T, ctx context.Context, name string, check func() bool) {
	t.Helper()
	for !check() {
		select {
		case <-ctx.Done():
			t.Fatalf("waiting for %s: %v", name, ctx.Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}

func TestAPIProcess(t *testing.T) {
	if args := flag.Args(); len(args) > 0 && args[0] == "run-api" {
		os.Exit(start(args[1:]))
	}
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGTERM")
	}
	t.Run("default", func(t *testing.T) { checkAPIProcess(t, "") })
	t.Run("explicit", func(t *testing.T) { checkAPIProcess(t, "custom api.yaml") })
}

func checkAPIProcess(t *testing.T, path string) {
	t.Helper()
	httpAddr, rpcAddr := localAddresses(t)
	data, err := yaml.Marshal(map[string]any{
		"http": config.HTTPConfig{Addr: httpAddr}, "grpc": config.GRPCConfig{Addr: rpcAddr},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	var cmd *exec.Cmd
	if path == "" {
		cmd = apiCommand(t, ctx, data)
	} else {
		cmd = apiCommand(t, ctx, []byte("unknown: true"), "-config", path)
		if err := os.WriteFile(filepath.Join(cmd.Dir, path), data, 0600); err != nil {
			cancel()
			t.Fatal(err)
		}
	}
	var logs bytes.Buffer
	cmd.Stderr = &logs
	defer func() {
		cancel()
		if cmd.Process != nil && cmd.ProcessState == nil {
			_ = cmd.Wait()
		}
		if t.Failed() {
			t.Log(logs.String())
		}
	}()
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Timeout: 4 * time.Second}
	defer client.CloseIdleConnections()
	base := "http://" + httpAddr
	waitFor(t, ctx, "readiness", func() bool {
		res, err := client.Get(base + "/readyz")
		if err != nil {
			return false
		}
		defer func() { _ = res.Body.Close() }()
		return res.StatusCode == http.StatusOK
	})
	checkRPCProfile(t, ctx, rpcAddr)
	res, err := client.Get(base + "/api/v1/users/1")
	if err != nil {
		t.Fatal(err)
	}
	body, err := io.ReadAll(res.Body)
	_ = res.Body.Close()
	if err != nil || res.StatusCode != http.StatusOK || res.Header.Get("X-Request-ID") == "" || string(body) != `{"id":1,"name":"Alice"}` {
		t.Fatalf("user response: %d %s %v", res.StatusCode, body, err)
	}
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Wait(); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(logs.String(), "API servers stopped") || strings.Contains(logs.String(), `"level":"error"`) {
		t.Fatal("unexpected shutdown logs")
	}
}

func checkRPCProfile(t *testing.T, ctx context.Context, rpcAddr string) {
	t.Helper()
	conn, err := grpc.NewClient(rpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close() }()
	user, err := pb.NewUserServiceClient(conn).GetProfile(ctx, &pb.GetProfileRequest{Id: 1})
	if err != nil || user.GetName() != "Alice" {
		t.Fatalf("profile=%v err=%v", user, err)
	}
}
