package response

import (
	"encoding/json"
	"net/http"
)

type Problem struct {
	Type      string `json:"type"`
	Title     string `json:"title"`
	Status    int    `json:"status"`
	Code      string `json:"code"`
	Detail    string `json:"detail"`
	RequestID string `json:"request_id"`
}

func JSON(w http.ResponseWriter, status int, value any) {
	// Encode before committing headers so serialization failure is safe.
	data, err := json.Marshal(value)
	if err != nil {
		Error(w, http.StatusInternalServerError, "internal_error", "The request could not be completed.")
		return
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n')) // A disconnected client cannot receive another response.
}

func Error(w http.ResponseWriter, status int, code, detail string) {
	p := Problem{Type: "urn:reservena:problem:" + code, Title: http.StatusText(status), Status: status, Code: code, Detail: detail, RequestID: w.Header().Get("X-Request-ID")}
	data, _ := json.Marshal(p) // This struct contains only JSON-safe primitive fields.
	w.Header().Set("Content-Type", "application/problem+json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(append(data, '\n'))
}
