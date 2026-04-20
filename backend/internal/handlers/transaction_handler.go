package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/bankflow/backend/internal/middleware"
	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/services"
	"github.com/go-chi/chi/v5"
)

type TransactionHandler struct {
	txService      *services.TransactionService
	accountService *services.AccountService
}

func NewTransactionHandler(txService *services.TransactionService, accountService *services.AccountService) *TransactionHandler {
	return &TransactionHandler{txService: txService, accountService: accountService}
}

func (h *TransactionHandler) ListTransactions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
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

	txns, total, err := h.accountService.GetTransactionHistory(r.Context(), account.AccountID, page, limit)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(buildTransactionListResponse(txns, total, page, limit))
}

func (h *TransactionHandler) Deposit(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	var req models.DepositRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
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

	txID, err := h.txService.Deposit(r.Context(), account.AccountID, req.Amount)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.TransactionIDResponse{TransactionID: txID})
}

func (h *TransactionHandler) Withdraw(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	var req models.WithdrawRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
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

	txID, err := h.txService.Withdraw(r.Context(), account.AccountID, req.Amount)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.TransactionIDResponse{TransactionID: txID})
}

func (h *TransactionHandler) Transfer(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	var req models.TransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		models.NewAppError("INVALID_INPUT", "Invalid request body.", 400).WriteJSON(w)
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

	txID, err := h.txService.Transfer(r.Context(), account.AccountID, req.RecipientAccountNumber, req.Amount)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.TransactionIDResponse{TransactionID: txID})
}

func (h *TransactionHandler) ReverseTransaction(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		models.ErrUnauthorized.WriteJSON(w)
		return
	}

	txID := chi.URLParam(r, "id")
	if txID == "" {
		models.ErrNotFound.WriteJSON(w)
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

	reversalID, err := h.txService.ReverseTransfer(r.Context(), account.AccountID, txID)
	if err != nil {
		if appErr, ok := err.(*models.AppError); ok {
			appErr.WriteJSON(w)
			return
		}
		models.WriteInternalError(w)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(models.TransactionIDResponse{TransactionID: reversalID})
}

func buildTransactionListResponse(txns []*models.Transaction, total, page, limit int) *models.TransactionListResponse {
	var responses []*models.TransactionResponse
	for _, t := range txns {
		responses = append(responses, &models.TransactionResponse{
			ID:                     t.ID,
			Type:                   t.Type,
			SenderAccountID:        t.SenderAccountID,
			RecipientAccountID:     t.RecipientAccountID,
			SenderAccountNumber:    t.SenderAccountNumber,
			RecipientAccountNumber: t.RecipientAccountNumber,
			Amount:                 t.Amount,
			Status:                 t.Status,
			FailureReason:          t.FailureReason,
			ReversalOf:             t.ReversalOf,
			Reversed:               t.Reversed,
			CreatedAt:              t.CreatedAt,
		})
	}
	if responses == nil {
		responses = []*models.TransactionResponse{}
	}
	return &models.TransactionListResponse{
		Transactions: responses,
		Total:        total,
		Page:         page,
		Limit:        limit,
	}
}
