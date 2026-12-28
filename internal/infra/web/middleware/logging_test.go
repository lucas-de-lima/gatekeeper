package middleware_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/lucas-de-lima/gatekeeper/internal/infra/logger"
	"github.com/lucas-de-lima/gatekeeper/internal/infra/web/middleware"
)

func TestRequestLogger_LogsFieldsAndRedactsSecrets(t *testing.T) {
	var buf bytes.Buffer
	log, err := logger.New("production", "info", &buf)
	if err != nil {
		t.Fatalf("logger.New failed: %v", err)
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Implicit 200 OK without explicit WriteHeader.
		_, _ = w.Write([]byte("ok"))
	})

	handler := middleware.RequestLogger(log)(next)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/items?token=supersecret", nil)
	req.Header.Set("Authorization", "Bearer top-secret-token")
	req.Header.Set("Cookie", "session=secret-cookie")
	ctx := logger.WithRequestID(req.Context(), "req-abc")
	ctx = logger.WithTenantID(ctx, "ten-xyz")
	req = req.WithContext(ctx)

	rr := httptest.NewRecorder()
	handler.ServeHTTP(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rr.Code)
	}

	var rec map[string]any
	if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
		t.Fatalf("invalid JSON log %q: %v", buf.String(), err)
	}

	if rec["level"] != "INFO" {
		t.Errorf("expected level=INFO, got %v", rec["level"])
	}
	if rec["method"] != http.MethodGet {
		t.Errorf("expected method=GET, got %v", rec["method"])
	}
	if rec["path"] != "/api/v1/items" {
		t.Errorf("expected path=/api/v1/items without query string, got %v", rec["path"])
	}
	if rec["status"] != float64(http.StatusOK) {
		t.Errorf("expected status=200, got %v", rec["status"])
	}
	if _, ok := rec["latency_ms"]; !ok {
		t.Errorf("expected latency_ms field in log record: %+v", rec)
	}
	if rec["request_id"] != "req-abc" {
		t.Errorf("expected request_id=req-abc, got %v", rec["request_id"])
	}
	if rec["tenant_id"] != "ten-xyz" {
		t.Errorf("expected tenant_id=ten-xyz, got %v", rec["tenant_id"])
	}

	raw := buf.String()
	for _, secret := range []string{"supersecret", "top-secret-token", "secret-cookie"} {
		if bytes.Contains([]byte(raw), []byte(secret)) {
			t.Errorf("log output leaked secret %q: %s", secret, raw)
		}
	}
}

func TestRequestLogger_LevelsByStatus(t *testing.T) {
	cases := []struct {
		name      string
		status    int
		wantLevel string
	}{
		{"2xx info", http.StatusCreated, "INFO"},
		{"4xx warn", http.StatusNotFound, "WARN"},
		{"5xx error", http.StatusInternalServerError, "ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			log, err := logger.New("production", "info", &buf)
			if err != nil {
				t.Fatalf("logger.New failed: %v", err)
			}

			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				w.WriteHeader(http.StatusOK) // duplicate WriteHeader must be ignored
			})

			req := httptest.NewRequest(http.MethodPost, "/test", nil)
			rr := httptest.NewRecorder()
			middleware.RequestLogger(log)(next).ServeHTTP(rr, req)

			var rec map[string]any
			if err := json.Unmarshal(buf.Bytes(), &rec); err != nil {
				t.Fatalf("invalid JSON log %q: %v", buf.String(), err)
			}
			if rec["level"] != tc.wantLevel {
				t.Errorf("expected level=%s, got %v", tc.wantLevel, rec["level"])
			}
			if rec["status"] != float64(tc.status) {
				t.Errorf("expected status=%d, got %v", tc.status, rec["status"])
			}
		})
	}
}
