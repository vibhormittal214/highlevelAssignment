package repository

import (
	"context"
	"errors"
	"time"

	"github.com/bankflow/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type ScheduleRepository interface {
	CreateSchedule(ctx context.Context, s *models.ScheduledPayment) error
	ListSchedulesByUser(ctx context.Context, userID string) ([]*models.ScheduledPayment, error)
	GetScheduleByID(ctx context.Context, id string) (*models.ScheduledPayment, error)
	CancelSchedule(ctx context.Context, id, userID string) (bool, error)
	GetDueSchedules(ctx context.Context, tx pgx.Tx) ([]*models.ScheduledPayment, error)
	UpdateScheduleAfterExecution(ctx context.Context, tx pgx.Tx, id string, nextRunAt *time.Time, status string) error
}

type scheduleRepository struct {
	pool *pgxpool.Pool
}

func NewScheduleRepository(pool *pgxpool.Pool) ScheduleRepository {
	return &scheduleRepository{pool: pool}
}

func (r *scheduleRepository) CreateSchedule(ctx context.Context, s *models.ScheduledPayment) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := r.pool.Exec(ctx,
		`INSERT INTO scheduled_payments
		 (id, user_id, sender_account_id, recipient_account_number, amount, type, frequency, scheduled_at, next_run_at, status)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		s.ID, s.UserID, s.SenderAccountID, s.RecipientAccountNumber,
		s.Amount, s.Type, s.Frequency, s.ScheduledAt, s.NextRunAt, s.Status,
	)
	return err
}

func (r *scheduleRepository) ListSchedulesByUser(ctx context.Context, userID string) ([]*models.ScheduledPayment, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	rows, err := r.pool.Query(ctx,
		`SELECT id, user_id, sender_account_id, recipient_account_number, amount, type, frequency,
		        scheduled_at, next_run_at, status, created_at
		 FROM scheduled_payments WHERE user_id = $1
		 ORDER BY created_at DESC`,
		userID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.ScheduledPayment
	for rows.Next() {
		var s models.ScheduledPayment
		if err := rows.Scan(&s.ID, &s.UserID, &s.SenderAccountID, &s.RecipientAccountNumber,
			&s.Amount, &s.Type, &s.Frequency, &s.ScheduledAt, &s.NextRunAt, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, rows.Err()
}

func (r *scheduleRepository) GetScheduleByID(ctx context.Context, id string) (*models.ScheduledPayment, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var s models.ScheduledPayment
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, sender_account_id, recipient_account_number, amount, type, frequency,
		        scheduled_at, next_run_at, status, created_at
		 FROM scheduled_payments WHERE id = $1`,
		id,
	).Scan(&s.ID, &s.UserID, &s.SenderAccountID, &s.RecipientAccountNumber,
		&s.Amount, &s.Type, &s.Frequency, &s.ScheduledAt, &s.NextRunAt, &s.Status, &s.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &s, nil
}

// CancelSchedule updates status to cancelled only for the owning user. Returns (true, nil) if row was updated.
func (r *scheduleRepository) CancelSchedule(ctx context.Context, id, userID string) (bool, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	tag, err := r.pool.Exec(ctx,
		`UPDATE scheduled_payments SET status = 'cancelled'
		 WHERE id = $1 AND user_id = $2 AND status = 'active'`,
		id, userID,
	)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

// GetDueSchedules selects payments due for execution with SKIP LOCKED to prevent double-execution.
func (r *scheduleRepository) GetDueSchedules(ctx context.Context, tx pgx.Tx) ([]*models.ScheduledPayment, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	rows, err := tx.Query(ctx,
		`SELECT id, user_id, sender_account_id, recipient_account_number, amount, type, frequency,
		        scheduled_at, next_run_at, status, created_at
		 FROM scheduled_payments
		 WHERE status = 'active' AND next_run_at <= NOW()
		 FOR UPDATE SKIP LOCKED`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*models.ScheduledPayment
	for rows.Next() {
		var s models.ScheduledPayment
		if err := rows.Scan(&s.ID, &s.UserID, &s.SenderAccountID, &s.RecipientAccountNumber,
			&s.Amount, &s.Type, &s.Frequency, &s.ScheduledAt, &s.NextRunAt, &s.Status, &s.CreatedAt); err != nil {
			return nil, err
		}
		schedules = append(schedules, &s)
	}
	return schedules, rows.Err()
}

func (r *scheduleRepository) UpdateScheduleAfterExecution(ctx context.Context, tx pgx.Tx, id string, nextRunAt *time.Time, status string) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx,
		`UPDATE scheduled_payments SET next_run_at = COALESCE($1, next_run_at), status = $2 WHERE id = $3`,
		nextRunAt, status, id,
	)
	return err
}
