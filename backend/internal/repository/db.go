package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Migrate applies idempotent schema changes that may not yet exist in an already-initialised
// database. Safe to call on every startup — all statements use IF NOT EXISTS / IF EXISTS guards.
func Migrate(pool *pgxpool.Pool) error {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	migrations := []string{
		// Reversal support — added after initial schema release.
		`ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversal_of UUID REFERENCES transactions(id)`,
		`ALTER TABLE IF EXISTS transactions ADD COLUMN IF NOT EXISTS reversed BOOLEAN NOT NULL DEFAULT false`,
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_transactions_reversal_of ON transactions(reversal_of) WHERE reversal_of IS NOT NULL`,

		// Remove duplicate IMPS records written by the old two-records-per-transfer code.
		// Both records shared the same sender, recipient, amount, status, and created_at
		// (PostgreSQL NOW() is stable within a transaction), so we keep the one with the
		// smaller UUID and delete its twin.
		`DELETE FROM transactions a
		 USING transactions b
		 WHERE a.type                = 'imps_transfer'
		   AND b.type                = 'imps_transfer'
		   AND a.sender_account_id   = b.sender_account_id
		   AND a.recipient_account_id = b.recipient_account_id
		   AND a.amount              = b.amount
		   AND a.status              = b.status
		   AND a.created_at          = b.created_at
		   AND a.reversal_of         IS NULL
		   AND b.reversal_of         IS NULL
		   AND a.id                  > b.id
		   AND NOT EXISTS (SELECT 1 FROM transactions c WHERE c.reversal_of = a.id)`,
	}

	for _, sql := range migrations {
		if _, err := pool.Exec(ctx, sql); err != nil {
			return err
		}
	}
	return nil
}

func NewPool(dsn string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}
	config.MaxConns = 10

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}
	return pool, nil
}

func WithTimeout(parent context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(parent, 5*time.Second)
}
