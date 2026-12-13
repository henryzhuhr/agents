package adapter

import (
	"bytes"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"example.com/gin-layout/pkg/logger/handler"
)

func TestGinDiagnostics(t *testing.T) {
	oldDebug, oldRoute := gin.DebugPrintFunc, gin.DebugPrintRouteFunc
	oldOut, oldErr, oldMode := gin.DefaultWriter, gin.DefaultErrorWriter, gin.Mode()
	t.Cleanup(func() {
		gin.DebugPrintFunc, gin.DebugPrintRouteFunc = oldDebug, oldRoute
		gin.DefaultWriter, gin.DefaultErrorWriter = oldOut, oldErr
		gin.SetMode(oldMode)
	})
	core, logs := observer.New(zapcore.DebugLevel)
	ginLog := NewGin(slog.New(handler.NewZap(core, handler.Options{})))
	gin.DebugPrintFunc = ginLog.DebugPrint
	gin.DebugPrintRouteFunc = ginLog.DebugPrintRoute
	gin.DefaultWriter = ginLog.Writer()
	gin.DefaultErrorWriter = ginLog.ErrorWriter()
	gin.SetMode(gin.DebugMode)
	engine := gin.New()
	logs.TakeAll()
	engine.GET("/test", func(c *gin.Context) { c.Status(204) })
	routes := logs.TakeAll()
	if len(routes) != 1 || routes[0].Level != zapcore.DebugLevel || routes[0].ContextMap()["path"] != "/test" || routes[0].ContextMap()["component"] != "gin" {
		t.Fatalf("route diagnostics: %+v", routes)
	}
	gin.DebugPrintFunc("[WARNING] %s\n", "framework warning")
	if err := engine.Run("invalid::address"); err == nil {
		t.Fatal("expected invalid listen address")
	}
	records := logs.TakeAll()
	var warning, failure bool
	for _, record := range records {
		if record.Level == zapcore.WarnLevel && record.Message == "framework warning" {
			warning = true
		}
		if record.Level == zapcore.ErrorLevel && strings.Contains(record.Message, "address") {
			failure = true
		}
	}
	if !warning || !failure {
		t.Fatalf("missing framework diagnostics: %+v", records)
	}
	gin.SetMode(gin.ReleaseMode)
	gin.New().GET("/silent", func(c *gin.Context) { c.Status(204) })
	if logs.Len() != 0 {
		t.Fatal("release mode unexpectedly emitted debug callbacks")
	}
	// Direct writer output still reaches the same handler in release mode.
	if _, err := fmt.Fprintln(gin.DefaultWriter, "writer diagnostic"); err != nil {
		t.Fatal(err)
	}
	if logs.Len() != 1 || logs.All()[0].Level != zapcore.DebugLevel {
		t.Fatal(logs.All())
	}
}

func TestNewGinDoesNotModifyGlobals(t *testing.T) {
	oldDebug, oldRoute := gin.DebugPrintFunc, gin.DebugPrintRouteFunc
	oldOut, oldErr, oldMode := gin.DefaultWriter, gin.DefaultErrorWriter, gin.Mode()
	t.Cleanup(func() {
		gin.DebugPrintFunc, gin.DebugPrintRouteFunc = oldDebug, oldRoute
		gin.DefaultWriter, gin.DefaultErrorWriter = oldOut, oldErr
	})
	var out, errOut bytes.Buffer
	var debugCalls, routeCalls int
	gin.DefaultWriter, gin.DefaultErrorWriter = &out, &errOut
	gin.DebugPrintFunc = func(string, ...any) { debugCalls++ }
	gin.DebugPrintRouteFunc = func(string, string, string, int) { routeCalls++ }
	core, logs := observer.New(zapcore.DebugLevel)
	first := NewGin(slog.New(handler.NewZap(core, handler.Options{})))
	otherCore, otherLogs := observer.New(zapcore.DebugLevel)
	second := NewGin(slog.New(handler.NewZap(otherCore, handler.Options{})))
	first.DebugPrint("first")
	second.DebugPrint("second")
	if logs.Len() != 1 || otherLogs.Len() != 1 || logs.All()[0].Message != "first" || otherLogs.All()[0].Message != "second" {
		t.Fatal("adapter instances must retain their own loggers")
	}
	gin.DebugPrintFunc("sentinel")
	gin.DebugPrintRouteFunc("GET", "/", "sentinel", 1)
	if debugCalls != 1 || routeCalls != 1 || gin.DefaultWriter != &out || gin.DefaultErrorWriter != &errOut || gin.Mode() != oldMode {
		t.Fatal("constructing or using an adapter changed Gin globals")
	}
}
