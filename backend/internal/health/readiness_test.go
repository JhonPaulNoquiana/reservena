package health

import (
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestReadiness(t *testing.T) {
	for _, tc := range []struct {
		name   string
		check  func(context.Context) error
		status int
		body   string
	}{
		{"disabled", nil, 503, "database_disabled"}, {"ready", func(context.Context) error { return nil }, 200, `"status":"ready"`},
		{"failure", func(context.Context) error { return errors.New("private connection details") }, 503, "not_ready"},
		{"timeout", func(ctx context.Context) error { <-ctx.Done(); return ctx.Err() }, 503, "not_ready"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			Readiness(tc.check, 20*time.Millisecond).ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/ready", nil))
			if w.Code != tc.status || !strings.Contains(w.Body.String(), tc.body) || strings.Contains(w.Body.String(), "private") || w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("incorrect readiness result")
			}
			if !strings.Contains(w.Header().Get("Content-Type"), "json") {
				t.Fatal("missing JSON content type")
			}
		})
	}
}

func TestConcurrentReadiness(t *testing.T) {
	h := Readiness(func(context.Context) error { return nil }, time.Second)
	var wg sync.WaitGroup
	for range 32 {
		wg.Go(func() {
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/ready", nil))
			if w.Code != 200 {
				t.Error("concurrent readiness failed")
			}
		})
	}
	wg.Wait()
}
