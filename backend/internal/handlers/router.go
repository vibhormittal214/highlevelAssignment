package handlers

import (
	"encoding/json"
	"net/http"

	mw "github.com/bankflow/backend/internal/middleware"
	"github.com/bankflow/backend/internal/repository"
	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
)

type Handlers struct {
	Auth        *AuthHandler
	Account     *AccountHandler
	Transaction *TransactionHandler
	Schedule    *ScheduleHandler
}

func NewRouter(h *Handlers, sessionRepo repository.SessionRepository) http.Handler {
	r := chi.NewRouter()

	// Global middleware
	r.Use(chimw.Recoverer)
	r.Use(mw.Logger)
	r.Use(mw.RequireJSON)

	// Health check (no auth)
	r.Get("/health", func(w http.ResponseWriter, req *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	})

	r.Route("/api/v1", func(r chi.Router) {
		// Public auth routes
		r.Route("/auth", func(r chi.Router) {
			r.Post("/signup", h.Auth.Signup)
			r.Post("/login", h.Auth.Login)
			r.With(mw.SessionMiddleware(sessionRepo)).Post("/logout", h.Auth.Logout)
		})

		// Protected routes — all require valid session
		r.Group(func(r chi.Router) {
			r.Use(mw.SessionMiddleware(sessionRepo))

			r.Get("/accounts/me", h.Account.GetMe)

			r.Get("/transactions", h.Transaction.ListTransactions)
			r.Post("/transactions/deposit", h.Transaction.Deposit)
			r.Post("/transactions/withdraw", h.Transaction.Withdraw)
			r.Post("/transactions/transfer", h.Transaction.Transfer)
			r.Post("/transactions/{id}/reverse", h.Transaction.ReverseTransaction)

			r.Get("/schedules", h.Schedule.ListSchedules)
			r.Post("/schedules", h.Schedule.CreateSchedule)
			r.Delete("/schedules/{id}", h.Schedule.CancelSchedule)
		})
	})

	return r
}
