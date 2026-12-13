package health

import (
	"github.com/JhonPaulNoquiana/reservena/backend/internal/platform/response"
	"net/http"
)

type status struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

func Handler(service string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		response.JSON(w, http.StatusOK, struct {
			Data      status `json:"data"`
			RequestID string `json:"request_id"`
		}{Data: status{Status: "ok", Service: service}, RequestID: w.Header().Get("X-Request-ID")})
	}
}
