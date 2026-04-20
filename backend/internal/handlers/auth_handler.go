package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/bankflow/backend/internal/middleware"
	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/services"
)

type AuthHandler struct {
	userService *services.UserService
	authService *services.AuthService
	sessionTTL  time.Duration
}

func NewAuthHandler(userService *services.UserService, authService *services.AuthService, sessionTTLHours int) *AuthHandler {
	return &AuthHandler{
		userService: userService,
		authService: authService,
		sessionTTL:  time.Duration(sessionTTLHours) * time.Hour,
	}
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) {
	var req models.SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
		return
	}

	result, err := h.userService.Signup(r.Context(), &req)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	if result.Session != nil {
		h.setSessionCookie(w, result.Session)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{
		"account_number": result.AccountNumber,
		"message":        "Account created successfully.",
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
		return
	}

	session, err := h.authService.Login(r.Context(), req.Email, req.Password)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	h.setSessionCookie(w, session)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged in successfully."})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(middleware.CookieName)
	if err != nil {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	_ = h.authService.Logout(r.Context(), cookie.Value)

	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Logged out successfully."})
}

func (h *AuthHandler) setSessionCookie(w http.ResponseWriter, session *models.Session) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CookieName,
		Value:    session.ID,
		Path:     "/",
		Expires:  session.ExpiresAt,
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}
