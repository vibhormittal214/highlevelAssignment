package middleware

import (
	"encoding/json"
	"net/http"
	"strings"
)

// RequireJSON rejects mutating requests that do not declare Content-Type: application/json.
// This provides CSRF defence in addition to SameSite=Strict cookies.
func RequireJSON(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut || r.Method == http.MethodPatch || r.Method == http.MethodDelete {
			ct := r.Header.Get("Content-Type")
			if !strings.HasPrefix(ct, "application/json") {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnsupportedMediaType)
				json.NewEncoder(w).Encode(map[string]string{
					"error":   "INVALID_CONTENT_TYPE",
					"message": "Content-Type must be application/json.",
				})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
