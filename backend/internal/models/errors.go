package models

import (
	"encoding/json"
	"net/http"
)

type AppError struct {
	Code       string `json:"error"`
	Message    string `json:"message"`
	HTTPStatus int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

func (e *AppError) WriteJSON(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.HTTPStatus)
	json.NewEncoder(w).Encode(e)
}

func NewAppError(code, message string, status int) *AppError {
	return &AppError{Code: code, Message: message, HTTPStatus: status}
}

// Predefined application errors matching HLD section 13.3.
var (
	ErrUnauthorized = NewAppError("UNAUTHORIZED", "Authentication required. Please log in.", http.StatusUnauthorized)
	ErrForbidden    = NewAppError("FORBIDDEN", "You do not have permission to perform this action.", http.StatusForbidden)
	ErrNotFound     = NewAppError("NOT_FOUND", "The requested resource was not found.", http.StatusNotFound)

	ErrAccountRestricted    = NewAppError("ACCOUNT_RESTRICTED", "Your PAN is associated with a dormant or suspended account. Please visit a branch to reactivate it.", http.StatusConflict)
	ErrSerializationFailure = NewAppError("SERIALIZATION_FAILURE", "Transaction could not be completed due to a concurrency conflict. Please try again.", http.StatusConflict)

	ErrInsufficientFunds = NewAppError("INSUFFICIENT_FUNDS", "Insufficient balance to complete this transaction.", http.StatusUnprocessableEntity)
	ErrAccountNotFound   = NewAppError("ACCOUNT_NOT_FOUND", "The recipient account number does not exist.", http.StatusUnprocessableEntity)
	ErrAccountInactive   = NewAppError("ACCOUNT_INACTIVE", "The account is not active and cannot send or receive transfers.", http.StatusUnprocessableEntity)
	ErrLimitExceeded     = NewAppError("LIMIT_EXCEEDED", "The transfer amount exceeds the configured IMPS per-transaction limit.", http.StatusUnprocessableEntity)
	ErrInvalidAmount     = NewAppError("INVALID_AMOUNT", "Amount must be greater than zero with a maximum of 2 decimal places.", http.StatusUnprocessableEntity)

	ErrServiceUnavailable = NewAppError("SERVICE_UNAVAILABLE", "The service is temporarily unavailable. Please try again shortly.", http.StatusServiceUnavailable)
	ErrInvalidCredentials = NewAppError("INVALID_CREDENTIALS", "Invalid email or password.", http.StatusUnauthorized)
	ErrEmailTaken         = NewAppError("EMAIL_TAKEN", "An account with this email already exists.", http.StatusConflict)
	ErrPANTaken           = NewAppError("PAN_TAKEN", "An account with this PAN already exists.", http.StatusConflict)
	ErrSelfTransfer       = NewAppError("SELF_TRANSFER", "You cannot transfer money to your own account.", http.StatusUnprocessableEntity)
	ErrScheduleNotActive = NewAppError("SCHEDULE_NOT_ACTIVE", "Only active schedules can be cancelled.", http.StatusUnprocessableEntity)
	ErrAlreadyReversed   = NewAppError("ALREADY_REVERSED", "This transaction has already been reversed.", http.StatusConflict)
	ErrNotReversible     = NewAppError("NOT_REVERSIBLE", "Only successful outbound IMPS transfers that have not been reversed can be reversed.", http.StatusUnprocessableEntity)
	ErrDailyLimitExceeded = NewAppError("DAILY_LIMIT_EXCEEDED", "This transfer would exceed the recipient's daily IMPS receiving limit of ₹2,00,000.", http.StatusUnprocessableEntity)
)

// WriteJSONError writes a generic internal server error.
func WriteInternalError(w http.ResponseWriter) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{
		"error":   "INTERNAL_ERROR",
		"message": "An unexpected error occurred.",
	})
}
