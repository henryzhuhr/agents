package router_test

import (
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"example.com/gin-layout/internal/server/http/router"
	"example.com/gin-layout/internal/store/memory"
	"example.com/gin-layout/internal/svc"
)

func TestMemoryAPI(t *testing.T) {
	engine, err := router.New(&svc.ServiceContext{
		Logger: slog.New(slog.DiscardHandler),
		Users:  memory.DemoUsers(),
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		path   string
		status int
		body   string
	}{
		{"/readyz", http.StatusOK, `{"status":"ok"}`},
		{"/api/v1/users/1", http.StatusOK, `{"id":1,"name":"Alice"}`},
		{"/api/v1/users/0", http.StatusBadRequest, `{"error":"invalid user ID"}`},
		{"/api/v1/users/abc", http.StatusBadRequest, `{"error":"invalid user ID"}`},
		{"/api/v1/users/2", http.StatusNotFound, `{"error":"user not found"}`},
	} {
		res := httptest.NewRecorder()
		engine.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tc.path, nil))
		if res.Code != tc.status || res.Body.String() != tc.body || res.Header().Get("X-Request-ID") == "" {
			t.Errorf("%s: %d %s headers=%v", tc.path, res.Code, res.Body, res.Header())
		}
	}
}
