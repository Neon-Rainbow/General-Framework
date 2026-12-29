package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"backend/config"
	"backend/pkg/response"
)

func initTestConfig(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	content := `
[server]
host = "127.0.0.1"
port = "8080"
mode = "test"
version = "v1"

[log]
file_path = ""
level = "error"
max_body_bytes = 1024
`
	if err := os.WriteFile(cfgPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}
	if err := config.Init(cfgPath, false); err != nil {
		t.Fatalf("init test config: %v", err)
	}
}

func TestRouterEndpoints(t *testing.T) {
	initTestConfig(t)
	engine := NewEngine()

	t.Run("GET /ping", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
		var body response.Body
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if body.Code != response.CodeOK || body.RequestID == "" {
			t.Fatalf("unexpected response body: %+v", body)
		}
	})

	t.Run("GET /healthz", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d", rec.Code)
		}
	})

	t.Run("404 NoRoute", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/does-not-exist", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404, got %d", rec.Code)
		}
		var body response.Body
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("unmarshal 404 body: %v", err)
		}
		if body.Code != response.CodeNotFound {
			t.Fatalf("expected code %d, got %d", response.CodeNotFound, body.Code)
		}
	})

	t.Run("405 NoMethod", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodDelete, "/ping", nil)
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusMethodNotAllowed {
			t.Fatalf("expected 405, got %d", rec.Code)
		}
	})
}
