package repository

import (
	"context"
	"errors"

	"github.com/bankflow/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionRepository interface {
	CreateTransaction(ctx context.Context, tx pgx.Tx, t *models.Transaction) error
	RecordFailedTransaction(ctx context.Context, t *models.Transaction) error
	ListTransactionsByAccount(ctx context.Context, accountID string, limit, offset int) ([]*models.Transaction, int, error)
	GetTransactionByID(ctx context.Context, id string) (*models.Transaction, error)
	GetTransactionByIDForUpdate(ctx context.Context, tx pgx.Tx, id string) (*models.Transaction, error)
	MarkTransactionReversed(ctx context.Context, tx pgx.Tx, id string) error
	GetDailyTransferredToPair(ctx context.Context, tx pgx.Tx, senderAccountID, recipientAccountID string) (float64, error)
}

type transactionRepository struct {
	pool *pgxpool.Pool
}

func NewTransactionRepository(pool *pgxpool.Pool) TransactionRepository {
	return &transactionRepository{pool: pool}
}

// RecordFailedTransaction inserts a failed transaction row outside any serializable transaction,
// so the record persists even though the money-movement transaction was rolled back.
func (r *transactionRepository) RecordFailedTransaction(ctx context.Context, t *models.Transaction) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO transactions
		 (id, type, sender_account_id, recipient_account_id, amount, status, failure_reason, reversal_of, reversed)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		t.ID, t.Type, t.SenderAccountID, t.RecipientAccountID,
		t.Amount, t.Status, t.FailureReason, t.ReversalOf, t.Reversed,
	)
	return err
}

func (r *transactionRepository) CreateTransaction(ctx context.Context, tx pgx.Tx, t *models.Transaction) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx,
		`INSERT INTO transactions
		 (id, type, sender_account_id, recipient_account_id, amount, status, failure_reason, reversal_of, reversed)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
		t.ID, t.Type, t.SenderAccountID, t.RecipientAccountID,
		t.Amount, t.Status, t.FailureReason, t.ReversalOf, t.Reversed,
	)
	return err
}

func (r *transactionRepository) ListTransactionsByAccount(ctx context.Context, accountID string, limit, offset int) ([]*models.Transaction, int, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var total int
	err := r.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM transactions
		 WHERE sender_account_id = $1 OR recipient_account_id = $1`,
		accountID,
	).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.pool.Query(ctx,
		`SELECT t.id, t.type, t.sender_account_id, t.recipient_account_id, t.amount, t.status,
		        t.failure_reason, t.reversal_of, t.reversed, t.created_at,
		        sa.account_number AS sender_account_number,
		        ra.account_number AS recipient_account_number
		 FROM transactions t
		 LEFT JOIN accounts sa ON sa.id = t.sender_account_id
		 LEFT JOIN accounts ra ON ra.id = t.recipient_account_id
		 WHERE t.sender_account_id = $1 OR t.recipient_account_id = $1
		 ORDER BY t.created_at DESC
		 LIMIT $2 OFFSET $3`,
		accountID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var txns []*models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(
			&t.ID, &t.Type, &t.SenderAccountID, &t.RecipientAccountID,
			&t.Amount, &t.Status, &t.FailureReason, &t.ReversalOf, &t.Reversed, &t.CreatedAt,
			&t.SenderAccountNumber, &t.RecipientAccountNumber,
		); err != nil {
			return nil, 0, err
		}
		txns = append(txns, &t)
	}
	return txns, total, rows.Err()
}

func (r *transactionRepository) GetTransactionByID(ctx context.Context, id string) (*models.Transaction, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var t models.Transaction
	err := r.pool.QueryRow(ctx,
		`SELECT id, type, sender_account_id, recipient_account_id, amount, status,
		        failure_reason, reversal_of, reversed, created_at
		 FROM transactions WHERE id = $1`,
		id,
	).Scan(&t.ID, &t.Type, &t.SenderAccountID, &t.RecipientAccountID,
		&t.Amount, &t.Status, &t.FailureReason, &t.ReversalOf, &t.Reversed, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetTransactionByIDForUpdate locks the row inside an open transaction (TOCTOU guard for reversals).
func (r *transactionRepository) GetTransactionByIDForUpdate(ctx context.Context, tx pgx.Tx, id string) (*models.Transaction, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var t models.Transaction
	err := tx.QueryRow(ctx,
		`SELECT id, type, sender_account_id, recipient_account_id, amount, status,
		        failure_reason, reversal_of, reversed, created_at
		 FROM transactions WHERE id = $1 FOR UPDATE`,
		id,
	).Scan(&t.ID, &t.Type, &t.SenderAccountID, &t.RecipientAccountID,
		&t.Amount, &t.Status, &t.FailureReason, &t.ReversalOf, &t.Reversed, &t.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// GetDailyTransferredToPair returns how much the given sender has successfully transferred
// to the given recipient today (midnight-to-now, UTC). Counting per sender→recipient pair
// means one user's test data cannot block another user from sending to the same account.
func (r *transactionRepository) GetDailyTransferredToPair(ctx context.Context, tx pgx.Tx, senderAccountID, recipientAccountID string) (float64, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var total float64
	err := tx.QueryRow(ctx,
		`SELECT COALESCE(SUM(amount), 0)::float8
		 FROM transactions
		 WHERE sender_account_id    = $1
		   AND recipient_account_id = $2
		   AND status     = 'success'
		   AND reversal_of IS NULL
		   AND reversed   = false
		   AND created_at >= CURRENT_DATE`,
		senderAccountID, recipientAccountID,
	).Scan(&total)
	return total, err
}

func (r *transactionRepository) MarkTransactionReversed(ctx context.Context, tx pgx.Tx, id string) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx, `UPDATE transactions SET reversed = true WHERE id = $1`, id)
	return err
}
