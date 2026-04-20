package models

import "time"

const (
	OutcomeSuccess = "success"
	OutcomeFailure = "failure"

	OpDeposit    = "deposit"
	OpWithdrawal = "withdrawal"
	OpTransfer   = "imps_transfer"
	OpReversal   = "imps_reversal"
	OpScheduled  = "scheduled_payment"
)

type AuditLog struct {
	ID                  string                 `db:"id"`
	OperationType       string                 `db:"operation_type"`
	InitiatorAccountID  *string                `db:"initiator_account_id"`
	TargetAccountID     *string                `db:"target_account_id"`
	Amount              *float64               `db:"amount"`
	Outcome             string                 `db:"outcome"`
	FailureReason       *string                `db:"failure_reason"`
	Metadata            map[string]interface{} `db:"metadata"`
	CreatedAt           time.Time              `db:"created_at"`
}

type AuditEntry struct {
	OperationType      string
	InitiatorAccountID *string
	TargetAccountID    *string
	Amount             *float64
	Outcome            string
	FailureReason      *string
	Metadata           map[string]interface{}
}
