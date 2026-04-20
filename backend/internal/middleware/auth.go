package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
)

const CookieName = "nexvault_session"

func SessionMiddleware(sessionRepo repository.SessionRepository) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			cookie, err := r.Cookie(CookieName)
			if err != nil {
				writeUnauthorized(w)
				return
			}

			session, err := sessionRepo.GetSessionByID(r.Context(), cookie.Value)
			if err != nil || session == nil {
				writeUnauthorized(w)
				return
			}

			if time.Now().After(session.ExpiresAt) {
				// Clean up the stale session asynchronously.
				go sessionRepo.DeleteSession(context.Background(), session.ID)
				writeUnauthorized(w)
				return
			}

			ctx := context.WithValue(r.Context(), models.SessionContextKey, session.UserID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func GetUserIDFromContext(ctx context.Context) (string, bool) {
	userID, ok := ctx.Value(models.SessionContextKey).(string)
	return userID, ok
}

func writeUnauthorized(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	json.NewEncoder(w).Encode(map[string]string{
		"error":   "UNAUTHORIZED",
		"message": "Authentication required. Please log in.",
	})
}
