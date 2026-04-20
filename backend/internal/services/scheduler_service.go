package services

import (
	"context"
	"log/slog"
	"time"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
	"github.com/jackc/pgx/v5/pgxpool"
)

type SchedulerService struct {
	pool           *pgxpool.Pool
	scheduleRepo   repository.ScheduleRepository
	txService      *TransactionService
	scheduleHelper *ScheduleService
}

func NewSchedulerService(pool *pgxpool.Pool, scheduleRepo repository.ScheduleRepository, txService *TransactionService, scheduleHelper *ScheduleService) *SchedulerService {
	return &SchedulerService{
		pool:           pool,
		scheduleRepo:   scheduleRepo,
		txService:      txService,
		scheduleHelper: scheduleHelper,
	}
}

// ExecuteDueSchedules polls for due scheduled payments and executes each as an IMPS transfer.
func (s *SchedulerService) ExecuteDueSchedules(ctx context.Context) {
	// Begin a transaction for SELECT FOR UPDATE SKIP LOCKED.
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		slog.Error("scheduler: failed to begin tx", "error", err)
		return
	}

	due, err := s.scheduleRepo.GetDueSchedules(ctx, tx)
	if err != nil {
		tx.Rollback(ctx)
		slog.Error("scheduler: failed to get due schedules", "error", err)
		return
	}

	if len(due) == 0 {
		tx.Rollback(ctx)
		return
	}

	// Execute each due schedule — the individual IMPS transfers have their own SERIALIZABLE transactions.
	for _, schedule := range due {
		execCtx, cancel := context.WithTimeout(ctx, 10*time.Second)

		_, transferErr := s.txService.Transfer(execCtx, schedule.SenderAccountID, schedule.RecipientAccountNumber, schedule.Amount)
		cancel()

		var newStatus string
		var nextRunAt *time.Time

		if transferErr == nil {
			if schedule.Type == models.ScheduleTypeOneTime {
				newStatus = models.ScheduleStatusCompleted
			} else {
				newStatus = models.ScheduleStatusActive
				next := s.scheduleHelper.advanceNextRun(time.Now(), *schedule.Frequency)
				nextRunAt = &next
			}
		} else {
			slog.Warn("scheduler: payment failed",
				"schedule_id", schedule.ID,
				"error", transferErr,
			)
			if schedule.Type == models.ScheduleTypeOneTime {
				newStatus = models.ScheduleStatusFailed
			} else {
				// Recurring: stay active, retry at next interval.
				newStatus = models.ScheduleStatusActive
				next := s.scheduleHelper.advanceNextRun(time.Now(), *schedule.Frequency)
				nextRunAt = &next
			}
		}

		if err := s.scheduleRepo.UpdateScheduleAfterExecution(ctx, tx, schedule.ID, nextRunAt, newStatus); err != nil {
			slog.Error("scheduler: failed to update schedule status",
				"schedule_id", schedule.ID,
				"error", err,
			)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		slog.Error("scheduler: failed to commit tx", "error", err)
		tx.Rollback(ctx)
	}
}
