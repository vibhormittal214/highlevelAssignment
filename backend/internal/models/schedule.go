package models

import "time"

const (
	ScheduleTypeOneTime   = "one_time"
	ScheduleTypeRecurring = "recurring"

	FreqDaily   = "daily"
	FreqWeekly  = "weekly"
	FreqMonthly = "monthly"

	ScheduleStatusActive    = "active"
	ScheduleStatusCompleted = "completed"
	ScheduleStatusCancelled = "cancelled"
	ScheduleStatusFailed    = "failed"
)

type ScheduledPayment struct {
	ID                     string     `db:"id"                      json:"id"`
	UserID                 string     `db:"user_id"                 json:"user_id"`
	SenderAccountID        string     `db:"sender_account_id"       json:"sender_account_id"`
	RecipientAccountNumber string     `db:"recipient_account_number" json:"recipient_account_number"`
	Amount                 float64    `db:"amount"                  json:"amount"`
	Type                   string     `db:"type"                    json:"type"`
	Frequency              *string    `db:"frequency"               json:"frequency"`
	ScheduledAt            *time.Time `db:"scheduled_at"            json:"scheduled_at"`
	NextRunAt              time.Time  `db:"next_run_at"             json:"next_run_at"`
	Status                 string     `db:"status"                  json:"status"`
	CreatedAt              time.Time  `db:"created_at"              json:"created_at"`
}

type CreateScheduleRequest struct {
	RecipientAccountNumber string     `json:"recipient_account_number"`
	Amount                 float64    `json:"amount"`
	Type                   string     `json:"type"`
	Frequency              *string    `json:"frequency,omitempty"`
	ScheduledAt            *time.Time `json:"scheduled_at,omitempty"`
}

type ScheduleIDResponse struct {
	ScheduleID string `json:"schedule_id"`
}
