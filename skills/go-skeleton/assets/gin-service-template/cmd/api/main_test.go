package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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
	"example.com/gin-layout/internal/mysqltest"
	pb "example.com/gin-layout/pkg/grpc/user/v1"
)

// 使用当前测试二进制的独立进程执行真实入口，避免污染父进程的 Gin 和 slog 全局状态。
func apiCommand(t *testing.T, ctx context.Context, data []byte) *exec.Cmd {
	t.Helper()
	path := filepath.Join(t.TempDir(), "api.yaml")
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(ctx, exe, "-test.run=^TestAPIProcess$", "--", "run-api") // #nosec G204 -- 只启动 os.Executable 返回的当前测试程序。
	cmd.Env = append(os.Environ(), "CONFIG_FILE="+path, "GIN_MODE=release")
	return cmd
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

func TestMySQLStartupError(t *testing.T) {
	db := mysqltest.New(t, "../..")
	cfg := db.Config
	cfg.Database += "-private-marker"
	data, err := yaml.Marshal(map[string]any{"infra": config.InfraConfig{MySQL: cfg}})
	if err != nil {
		t.Fatal(err)
	}
	expectStartupFailure(t, data, "mysql error 1049")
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
	if os.Args[len(os.Args)-1] == "run-api" {
		os.Exit(start())
	}
	if runtime.GOOS == "windows" {
		t.Skip("requires SIGTERM")
	}
	db := mysqltest.New(t, "../..")
	db.Migrate(t)
	db.Apply(t, "seeds/dev/002_seed_demo_user.sql")
	httpAddr, rpcAddr := localAddresses(t)
	data, err := yaml.Marshal(map[string]any{
		"http": config.HTTPConfig{Addr: httpAddr}, "grpc": config.GRPCConfig{Addr: rpcAddr},
		"infra": config.InfraConfig{MySQL: db.Config},
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	cmd := apiCommand(t, ctx, data)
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
	drainOrder(t, ctx, db, cmd, client, httpAddr)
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

func drainOrder(t *testing.T, ctx context.Context, db *mysqltest.DB, cmd *exec.Cmd, client *http.Client, httpAddr string) {
	t.Helper()

	// 用户行被锁住时下单，确认请求已经进入事务后再触发停机。
	tx, err := db.Pool.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec("UPDATE t_user SET name='Pending' WHERE id=1"); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		result <- postOrder(ctx, client, "http://"+httpAddr)
	}()
	waitFor(t, ctx, "order user lock", func() bool {
		return db.WaitingForUser(t, ctx)
	})
	if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
		t.Fatal(err)
	}
	waitFor(t, ctx, "HTTP listener shutdown", func() bool {
		c, err := net.DialTimeout("tcp", httpAddr, 100*time.Millisecond)
		if err != nil {
			return true
		}
		_ = c.Close()
		return false
	})
	if err := tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	if err := <-result; err != nil {
		t.Fatal(err)
	}
	var count int
	if err := db.Pool.QueryRow(`SELECT COUNT(*) FROM t_order o JOIN t_order_item i ON i.order_id=o.id
WHERE o.user_id=1 AND i.sku='BOOK' AND i.quantity=2`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("persisted items=%d err=%v", count, err)
	}
}

func postOrder(ctx context.Context, client *http.Client, base string) error {
	body := strings.NewReader(`{"user_id":1,"items":[{"sku":" BOOK ","quantity":2}]}`)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, base+"/api/v1/orders", body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Request-ID", "draining-order")
	res, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = res.Body.Close() }()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}
	var order struct {
		ID    uint64 `json:"id"`
		Items []struct {
			SKU      string `json:"sku"`
			Quantity int    `json:"quantity"`
		} `json:"items"`
	}
	if res.StatusCode != http.StatusCreated || res.Header.Get("X-Request-ID") != "draining-order" ||
		json.Unmarshal(data, &order) != nil || order.ID == 0 || len(order.Items) != 1 ||
		order.Items[0].SKU != "BOOK" || order.Items[0].Quantity != 2 {
		return fmt.Errorf("post order: status=%d body=%s", res.StatusCode, data)
	}
	return nil
}
