package models

import "time"

const (
	TypeDeposit    = "deposit"
	TypeWithdrawal = "withdrawal"
	TypeIMPS       = "imps_transfer"

	TxStatusSuccess = "success"
	TxStatusFailed  = "failed"
)

type Transaction struct {
	ID                    string    `db:"id"`
	Type                  string    `db:"type"`
	SenderAccountID       *string   `db:"sender_account_id"`
	RecipientAccountID    *string   `db:"recipient_account_id"`
	Amount                float64   `db:"amount"`
	Status                string    `db:"status"`
	FailureReason         *string   `db:"failure_reason"`
	ReversalOf            *string   `db:"reversal_of"`
	Reversed              bool      `db:"reversed"`
	CreatedAt             time.Time `db:"created_at"`
	// Populated via JOIN in list queries — not a DB column.
	SenderAccountNumber   *string   `db:"sender_account_number"`
	RecipientAccountNumber *string  `db:"recipient_account_number"`
}

type TransactionResponse struct {
	ID                     string    `json:"id"`
	Type                   string    `json:"type"`
	SenderAccountID        *string   `json:"sender_account_id,omitempty"`
	RecipientAccountID     *string   `json:"recipient_account_id,omitempty"`
	SenderAccountNumber    *string   `json:"sender_account_number,omitempty"`
	RecipientAccountNumber *string   `json:"recipient_account_number,omitempty"`
	Amount                 float64   `json:"amount"`
	Status                 string    `json:"status"`
	FailureReason          *string   `json:"failure_reason,omitempty"`
	ReversalOf             *string   `json:"reversal_of,omitempty"`
	Reversed               bool      `json:"reversed"`
	CreatedAt              time.Time `json:"created_at"`
}

type DepositRequest struct {
	Amount float64 `json:"amount"`
}

type WithdrawRequest struct {
	Amount float64 `json:"amount"`
}

type TransferRequest struct {
	RecipientAccountNumber string  `json:"recipient_account_number"`
	Amount                 float64 `json:"amount"`
}

type TransactionIDResponse struct {
	TransactionID string `json:"transaction_id"`
}

type TransactionListResponse struct {
	Transactions []*TransactionResponse `json:"transactions"`
	Total        int                    `json:"total"`
	Page         int                    `json:"page"`
	Limit        int                    `json:"limit"`
}
