package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"backend/pkg/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func TestLoggerBodyPreservedTruncatedAndHeadersRedacted(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zap.InfoLevel)
	logger := zap.New(core)

	r := gin.New()
	r.Use(RequestID(), Logger(logger, 10))
	var handlerSawBody string
	r.POST("/echo", func(c *gin.Context) {
		raw, err := io.ReadAll(c.Request.Body)
		if err != nil {
			t.Errorf("read body in handler: %v", err)
		}
		handlerSawBody = string(raw)
		response.OK(c, gin.H{"len": len(raw)})
	})

	payload := "0123456789ABCDEF-full-body"
	req := httptest.NewRequest(http.MethodPost, "/echo?foo=bar", strings.NewReader(payload))
	req.Header.Set("Authorization", "Bearer super-secret-token")
	req.Header.Set("X-Custom", "visible")
	req.Header.Set(HeaderRequestID, "req-123")
	rec := httptest.NewRecorder()

	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", rec.Code)
	}
	if handlerSawBody != payload {
		t.Fatalf("handler did not receive full body: got %q, want %q", handlerSawBody, payload)
	}
	if rec.Header().Get(HeaderRequestID) != "req-123" {
		t.Fatalf("expected echoed request id req-123, got %q", rec.Header().Get(HeaderRequestID))
	}

	entries := logs.All()
	if len(entries) != 1 {
		t.Fatalf("expected 1 log entry, got %d", len(entries))
	}
	fields := entries[0].ContextMap()
	if body, _ := fields["body"].(string); body != "0123456789...(truncated)" {
		t.Fatalf("expected truncated body log, got %q", body)
	}
	headers, ok := fields["headers"].(map[string]string)
	if !ok {
		t.Fatalf("expected headers map in log, got %T", fields["headers"])
	}
	if headers["Authorization"] != "[REDACTED]" {
		t.Fatalf("expected Authorization redacted, got %v", headers["Authorization"])
	}
	if headers["X-Custom"] != "visible" {
		t.Fatalf("expected X-Custom visible, got %v", headers["X-Custom"])
	}
}

func TestRecoveryReturnsUnifiedJSON(t *testing.T) {
	gin.SetMode(gin.TestMode)

	core, logs := observer.New(zap.ErrorLevel)
	logger := zap.New(core)

	r := gin.New()
	r.Use(RequestID(), Recovery(logger, true))
	r.GET("/boom", func(c *gin.Context) {
		panic("unexpected failure")
	})

	req := httptest.NewRequest(http.MethodGet, "/boom", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", rec.Code)
	}
	var body response.Body
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("unmarshal recovery body: %v", err)
	}
	if body.Code != response.CodeInternalError {
		t.Fatalf("expected code %d, got %d", response.CodeInternalError, body.Code)
	}
	if body.RequestID == "" {
		t.Fatalf("expected generated request_id in error response")
	}
	if logs.Len() != 1 {
		t.Fatalf("expected 1 error log from recovery, got %d", logs.Len())
	}
}

func TestCORSPreflight(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.Use(CORS())
	r.GET("/ping", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	req := httptest.NewRequest(http.MethodOptions, "/ping", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 for OPTIONS, got %d", rec.Code)
	}
	if rec.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Fatalf("missing CORS allow-origin header")
	}
}
