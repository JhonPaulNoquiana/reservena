package httpserver

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/config"
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/response"
)

func fixture(t *testing.T) http.Handler {
	t.Helper()
	c, err := config.Load(func(string) string { return "" })
	if err != nil {
		t.Fatal(err)
	}
	return Router(c, slog.New(slog.NewJSONHandler(io.Discard, nil)))
}

func TestHealth(t *testing.T) {
	w := httptest.NewRecorder()
	fixture(t).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/health", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("status=%d", w.Code)
	}
	if w.Header().Get("Content-Type") != "application/json; charset=utf-8" || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("missing JSON/cache headers")
	}
	var got struct {
		Data      struct{ Status, Service string }
		RequestID string `json:"request_id"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Data.Status != "ok" || got.Data.Service != "reservena-api" || got.RequestID == "" || got.RequestID != w.Header().Get("X-Request-ID") {
		t.Fatalf("invalid health body: %s", w.Body.String())
	}
	for _, h := range []string{"X-Content-Type-Options", "X-Frame-Options", "Content-Security-Policy", "Referrer-Policy", "Permissions-Policy"} {
		if w.Header().Get(h) == "" {
			t.Errorf("missing %s", h)
		}
	}
}

func TestRoutingErrors(t *testing.T) {
	for _, tc := range []struct {
		name, method, path string
		status             int
	}{{"unknown", "GET", "/unknown", 404}, {"method", "POST", "/api/v1/health", 405}, {"head", "HEAD", "/api/v1/health", 405}} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			fixture(t).ServeHTTP(w, httptest.NewRequest(tc.method, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status=%d", w.Code)
			}
			var p response.Problem
			if err := json.Unmarshal(w.Body.Bytes(), &p); err != nil {
				t.Fatal(err)
			}
			if p.Status != tc.status || p.Code == "" || p.RequestID == "" || w.Header().Get("Content-Type") != "application/problem+json; charset=utf-8" {
				t.Fatalf("invalid problem: %+v", p)
			}
			if tc.status == 405 && !strings.Contains(w.Header().Get("Allow"), "GET") {
				t.Fatal("Allow header lost")
			}
		})
	}
}

func TestAccountRoutingAndPreflights(t *testing.T) {
	handler := fixture(t)
	for _, tc := range []struct {
		name, method, path, requestMethod, requestHeaders string
		status                                            int
	}{
		{"disabled", "GET", "/api/v1/auth/me", "", "", 503},
		{"account_get", "OPTIONS", "/api/v1/auth/me", "GET", "authorization", 204},
		{"profile_sync", "OPTIONS", "/api/v1/auth/profile/sync", "POST", "authorization,content-type", 204},
		{"post_elsewhere", "OPTIONS", "/api/v1/auth/memberships", "POST", "authorization", 403},
		{"public_bearer_preflight", "OPTIONS", "/api/v1/health", "GET", "authorization", 403},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(tc.method, tc.path, nil)
			req.Header.Set("Origin", "http://localhost:5173")
			req.Header.Set("Access-Control-Request-Method", tc.requestMethod)
			req.Header.Set("Access-Control-Request-Headers", tc.requestHeaders)
			out := httptest.NewRecorder()
			handler.ServeHTTP(out, req)
			if out.Code != tc.status {
				t.Fatalf("expected HTTP %d, got %d", tc.status, out.Code)
			}
			if tc.status == 204 && (!strings.Contains(out.Header().Get("Access-Control-Allow-Headers"), "Authorization") ||
				out.Header().Get("Access-Control-Allow-Methods") != tc.requestMethod) {
				t.Fatal("account preflight did not allow the intended bearer request")
			}
			if tc.status == 503 && !strings.Contains(out.Body.String(), "auth_disabled") {
				t.Fatal("disabled account state was not reported")
			}
		})
	}
}

func TestCORS(t *testing.T) {
	for _, tc := range []struct {
		name, origin, method, requested, headers string
		status                                   int
		allow                                    bool
	}{
		{"allowed", "http://localhost:5173", "GET", "", "", 200, true},
		{"disallowed", "https://other.invalid", "GET", "", "", 403, false},
		{"preflight", "http://localhost:5173", "OPTIONS", "GET", "content-type,x-request-id", 204, true},
		{"bad_method", "http://localhost:5173", "OPTIONS", "DELETE", "", 403, true},
		{"bad_header", "http://localhost:5173", "OPTIONS", "GET", "x-unapproved", 403, true},
		{"no_origin", "", "GET", "", "", 200, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := httptest.NewRequest(tc.method, "/api/v1/health", nil)
			r.Header.Set("Origin", tc.origin)
			r.Header.Set("Access-Control-Request-Method", tc.requested)
			r.Header.Set("Access-Control-Request-Headers", tc.headers)
			w := httptest.NewRecorder()
			fixture(t).ServeHTTP(w, r)
			if w.Code != tc.status {
				t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
			}
			if (w.Header().Get("Access-Control-Allow-Origin") != "") != tc.allow {
				t.Fatal("incorrect origin permission")
			}
			if w.Header().Get("Access-Control-Allow-Credentials") != "" {
				t.Fatal("credentials must not be enabled")
			}
			if tc.status == 204 && (w.Header().Get("Access-Control-Allow-Methods") != "GET" || w.Body.Len() != 0) {
				t.Fatal("invalid preflight")
			}
		})
	}
}

func TestRequestID(t *testing.T) {
	for _, id := range []string{"", "valid-request-123", "invalid id", strings.Repeat("x", 100)} {
		r := httptest.NewRequest("GET", "/api/v1/health", nil)
		r.Header.Set("X-Request-ID", id)
		w := httptest.NewRecorder()
		fixture(t).ServeHTTP(w, r)
		got := w.Header().Get("X-Request-ID")
		if len(got) < 8 || (id == "valid-request-123" && got != id) || (id != "valid-request-123" && got == id) {
			t.Fatal("unsafe or missing request ID")
		}
	}
}

func TestLogsExcludeSensitiveRequestData(t *testing.T) {
	var logs bytes.Buffer
	c, _ := config.Load(func(string) string { return "" })
	handler := Router(c, slog.New(slog.NewJSONHandler(&logs, nil)))
	r := httptest.NewRequest("GET", "/unknown-private-path?secret=private-query", strings.NewReader("private-body"))
	r.Header.Set("Authorization", "Bearer private-authorization")
	r.Header.Set("Cookie", "private-cookie")
	r.Header.Set("X-Forwarded-For", "private-forwarded")
	handler.ServeHTTP(httptest.NewRecorder(), r)
	for _, secret := range []string{"private-path", "private-query", "private-body", "private-authorization", "private-cookie", "private-forwarded"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("sensitive data leaked into logs")
		}
	}
	var entry map[string]any
	if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
		t.Fatal(err)
	}
	if entry["request_id"] == "" || entry["status"] != float64(404) {
		t.Fatal("missing structured request metadata")
	}
}

func TestGracefulShutdown(t *testing.T) {
	c, _ := config.Load(func(string) string { return "" })
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	server := New(c, fixture(t))
	result := make(chan error, 1)
	go func() { result <- Serve(ctx, server, listener, c) }()
	client := &http.Client{Timeout: time.Second}
	res, err := client.Get("http://" + listener.Addr().String() + "/api/v1/health")
	if err != nil {
		t.Fatal(err)
	}
	if err := res.Body.Close(); err != nil {
		t.Fatal(err)
	}
	cancel()
	select {
	case err := <-result:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down")
	}
	if _, err := client.Get("http://" + listener.Addr().String() + "/api/v1/health"); err == nil {
		t.Fatal("server still accepts requests")
	}
}
