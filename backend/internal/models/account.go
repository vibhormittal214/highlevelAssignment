package models

import "time"

const (
	StatusActive    = "active"
	StatusDormant   = "dormant"
	StatusSuspended = "suspended"
)

type Account struct {
	ID            string    `db:"id"`
	UserID        string    `db:"user_id"`
	AccountNumber string    `db:"account_number"`
	Balance       float64   `db:"balance"`
	Status        string    `db:"status"`
	CreatedAt     time.Time `db:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"`
}

type AccountMeResponse struct {
	AccountID     string `json:"account_id"`
	AccountNumber string `json:"account_number"`
	Balance       string `json:"balance"`
	FullName      string `json:"full_name"`
	Status        string `json:"status"`
}
