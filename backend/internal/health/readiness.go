package health

import (
	"context"
	"net/http"
	"time"

	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/response"
)

func Readiness(check func(context.Context) error, timeout time.Duration) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		if check == nil {
			response.Error(w, http.StatusServiceUnavailable, "database_disabled", "Database connectivity is disabled.")
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel()
		if err := check(ctx); err != nil {
			response.Error(w, http.StatusServiceUnavailable, "not_ready", "The service is not ready.")
			return
		}
		response.JSON(w, http.StatusOK, struct {
			Data struct {
				Status string `json:"status"`
			} `json:"data"`
			RequestID string `json:"request_id"`
		}{Data: struct {
			Status string `json:"status"`
		}{Status: "ready"}, RequestID: w.Header().Get("X-Request-ID")})
	}
}
