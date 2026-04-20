package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/bankflow/backend/internal/middleware"
	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/services"
)

type AccountHandler struct {
	accountService *services.AccountService
}

func NewAccountHandler(accountService *services.AccountService) *AccountHandler {
	return &AccountHandler{accountService: accountService}
}

func (h *AccountHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	account, err := h.accountService.GetAccountDetails(r.Context(), userID)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(account)
}
