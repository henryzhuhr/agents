package ginmiddleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap/zapcore"
	"go.uber.org/zap/zaptest/observer"

	"example.com/gin-layout/pkg/logger"
	"example.com/gin-layout/pkg/logger/handler"
)

func TestHTTPLogging(t *testing.T) {
	mode := gin.Mode()
	gin.SetMode(gin.TestMode)
	t.Cleanup(func() { gin.SetMode(mode) })
	tests := []struct {
		name         string
		path         string
		method       string
		unmatched    bool
		requestID    string
		status       int
		panicHandler bool
		access       bool
	}{
		{name: "success", path: "/users/1?token=do-not-log", requestID: "known-id", status: http.StatusOK, access: true},
		{name: "not found", path: "/missing/private-marker?token=do-not-log", unmatched: true, requestID: "bad id", status: http.StatusNotFound, access: true},
		{name: "panic", path: "/users/1", requestID: "known-id", status: http.StatusInternalServerError, panicHandler: true, access: true},
		{name: "unmatched panic", path: "/missing/private-marker", unmatched: true, status: http.StatusInternalServerError, panicHandler: true, access: true},
		{name: "wrong method on probe", method: http.MethodPost, path: "/readyz", unmatched: true, status: http.StatusNotFound, access: true},
		{name: "health", path: "/readyz", status: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			core, logs := observer.New(zapcore.DebugLevel)
			log := slog.New(handler.NewZap(core, handler.Options{}))
			engine := gin.New()
			engine.Use(RequestID(), AccessLog(log), Recovery(log))
			if err := engine.SetTrustedProxies(nil); err != nil {
				t.Fatal(err)
			}
			engine.GET("/users/:id", func(c *gin.Context) {
				if tt.panicHandler {
					panic("private panic detail")
				}
				c.Status(http.StatusOK)
			})
			engine.GET("/readyz", func(c *gin.Context) { c.Status(http.StatusOK) })
			if tt.unmatched && tt.panicHandler {
				engine.NoRoute(func(*gin.Context) { panic("private panic detail") })
			}
			req := httptest.NewRequest(tt.method, tt.path, nil)
			req.Header.Set(RequestIDHeader, tt.requestID)
			response := httptest.NewRecorder()
			engine.ServeHTTP(response, req)
			if response.Code != tt.status {
				t.Fatalf("status=%d", response.Code)
			}
			id := response.Header().Get(RequestIDHeader)
			if !validRequestID.MatchString(id) || (tt.requestID == "known-id" && id != tt.requestID) {
				t.Fatalf("request id=%q", id)
			}
			var accessCount, errors int
			for _, entry := range logs.All() {
				fields := entry.ContextMap()
				if fields["request_id"] != id || fields["status"] != int64(tt.status) {
					t.Fatal(fields)
				}
				if strings.Contains(entry.Message, "do-not-log") || strings.Contains(fields["path"].(string), "?") {
					t.Fatal("query was logged")
				}
				if tt.unmatched && fields["path"] != "<unmatched>" {
					t.Errorf("unexpected path in %q: %v", entry.Message, fields["path"])
				}
				if entry.Message == "http request" {
					accessCount++
					if entry.Level != zapcore.InfoLevel {
						t.Fatal("access severity changed")
					}
					if strings.HasPrefix(tt.path, "/users/") && fields["path"] != "/users/:id" {
						t.Fatal("route template missing")
					}
				}
				if entry.Level == zapcore.ErrorLevel {
					errors++
					if fields["stack"] == "" || fields["error"] != "private panic detail" {
						t.Fatal(fields)
					}
				}
			}
			if tt.access && accessCount != 1 || !tt.access && accessCount != 0 {
				t.Fatalf("access count=%d", accessCount)
			}
			if tt.panicHandler {
				if errors != 1 || response.Body.String() != `{"error":"internal server error"}` {
					t.Fatalf("panic errors=%d response=%s", errors, response.Body)
				}
			} else if errors != 0 {
				t.Fatalf("unexpected errors=%d", errors)
			}
		})
	}
}

func TestRequestContextIsolation(t *testing.T) {
	core, logs := observer.New(zapcore.DebugLevel)
	log := slog.New(handler.NewZap(core, handler.Options{ContextAttrs: logger.ContextAttrs}))
	engine := gin.New()
	engine.Use(RequestID(), AccessLog(log), Recovery(log))
	engine.GET("/users/:id", func(c *gin.Context) {
		log.WarnContext(c.Request.Context(), "fallback", "user", c.Param("id"))
		panic("failed")
	})
	parent := logger.WithContextAttrs(t.Context(), slog.String("trace_id", "trace"), slog.String("request_id", "previous"))
	const count = 16
	var wg sync.WaitGroup
	for i := range count {
		wg.Go(func() {
			id := fmt.Sprintf("request-%d", i)
			req := httptest.NewRequestWithContext(parent, http.MethodGet, "/users/"+id, nil)
			req.Header.Set(RequestIDHeader, id)
			w := httptest.NewRecorder()
			engine.ServeHTTP(w, req)
			if w.Code != http.StatusInternalServerError || w.Header().Get(RequestIDHeader) != id {
				t.Errorf("wrong response for %s", id)
			}
		})
	}
	wg.Wait()
	seen := make(map[string]map[string]int)
	for _, entry := range logs.All() {
		fields := entry.ContextMap()
		id, _ := fields["request_id"].(string)
		if fields["trace_id"] != "trace" || entry.Message == "fallback" && id != fields["user"] {
			t.Fatalf("context mismatch: %v", fields)
		}
		var ids int
		for _, field := range entry.Context {
			if field.Key == "request_id" {
				ids++
			}
		}
		if ids != 1 {
			t.Fatalf("%s contains %d request IDs", entry.Message, ids)
		}
		if seen[id] == nil {
			seen[id] = make(map[string]int)
		}
		seen[id][entry.Message]++
	}
	for i := range count {
		got := seen[fmt.Sprintf("request-%d", i)]
		if got["fallback"] != 1 || got["panic recovered"] != 1 || got["http request"] != 1 {
			t.Errorf("request-%d logs: %v", i, got)
		}
	}
	if logger.ContextAttrs(parent)[1].Value.String() != "previous" {
		t.Fatal("parent context modified")
	}
}
