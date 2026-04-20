package repository

import (
	"context"
	"encoding/json"

	"github.com/bankflow/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AuditRepository interface {
	CreateAuditLog(ctx context.Context, entry *models.AuditEntry) error
	CreateAuditLogTx(ctx context.Context, tx pgx.Tx, entry *models.AuditEntry) error
}

type auditRepository struct {
	pool *pgxpool.Pool
}

func NewAuditRepository(pool *pgxpool.Pool) AuditRepository {
	return &auditRepository{pool: pool}
}

// CreateAuditLog uses a fresh pool connection (READ COMMITTED) so failures are
// persisted even when the surrounding SERIALIZABLE transaction has been rolled back.
func (r *auditRepository) CreateAuditLog(ctx context.Context, entry *models.AuditEntry) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	metaJSON, _ := json.Marshal(entry.Metadata)

	_, err := r.pool.Exec(ctx,
		`INSERT INTO audit_log (operation_type, initiator_account_id, target_account_id, amount, outcome, failure_reason, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		entry.OperationType, entry.InitiatorAccountID, entry.TargetAccountID,
		entry.Amount, entry.Outcome, entry.FailureReason, metaJSON,
	)
	return err
}

// CreateAuditLogTx writes the audit entry within the provided transaction (for success paths).
func (r *auditRepository) CreateAuditLogTx(ctx context.Context, tx pgx.Tx, entry *models.AuditEntry) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	metaJSON, _ := json.Marshal(entry.Metadata)

	_, err := tx.Exec(ctx,
		`INSERT INTO audit_log (operation_type, initiator_account_id, target_account_id, amount, outcome, failure_reason, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		entry.OperationType, entry.InitiatorAccountID, entry.TargetAccountID,
		entry.Amount, entry.Outcome, entry.FailureReason, metaJSON,
	)
	return err
}
