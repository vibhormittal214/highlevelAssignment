package services

import (
	"context"
	"time"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
	"github.com/google/uuid"
)

type ScheduleService struct {
	scheduleRepo repository.ScheduleRepository
	accountRepo  repository.AccountRepository
}

func NewScheduleService(scheduleRepo repository.ScheduleRepository, accountRepo repository.AccountRepository) *ScheduleService {
	return &ScheduleService{scheduleRepo: scheduleRepo, accountRepo: accountRepo}
}

func (s *ScheduleService) CreateSchedule(ctx context.Context, userID string, req *models.CreateScheduleRequest) (string, error) {
	if err := validateAmount(req.Amount); err != nil {
		return "", err
	}

	account, err := s.accountRepo.GetAccountByUserID(ctx, userID)
	if err != nil || account == nil {
		return "", models.ErrServiceUnavailable
	}
	if account.Status != models.StatusActive {
		return "", models.ErrAccountInactive
	}

	// Validate recipient exists.
	recipient, err := s.accountRepo.GetAccountByNumber(ctx, req.RecipientAccountNumber)
	if err != nil {
		return "", models.ErrServiceUnavailable
	}
	if recipient == nil {
		return "", models.ErrAccountNotFound
	}
	if recipient.Status != models.StatusActive {
		return "", models.ErrAccountInactive
	}

	var nextRunAt time.Time

	switch req.Type {
	case models.ScheduleTypeOneTime:
		if req.ScheduledAt == nil {
			return "", models.NewAppError("INVALID_INPUT", "scheduled_at is required for one-time payments.", 422)
		}
		if !req.ScheduledAt.After(time.Now()) {
			return "", models.NewAppError("INVALID_INPUT", "scheduled_at must be in the future.", 422)
		}
		nextRunAt = *req.ScheduledAt

	case models.ScheduleTypeRecurring:
		if req.Frequency == nil {
			return "", models.NewAppError("INVALID_INPUT", "frequency is required for recurring payments.", 422)
		}
		switch *req.Frequency {
		case models.FreqDaily, models.FreqWeekly, models.FreqMonthly:
		default:
			return "", models.NewAppError("INVALID_INPUT", "frequency must be daily, weekly, or monthly.", 422)
		}
		if req.ScheduledAt != nil && req.ScheduledAt.After(time.Now()) {
			nextRunAt = *req.ScheduledAt
		} else {
			nextRunAt = s.advanceNextRun(time.Now(), *req.Frequency)
		}

	default:
		return "", models.NewAppError("INVALID_INPUT", "type must be one_time or recurring.", 422)
	}

	scheduleID := uuid.New().String()
	sp := &models.ScheduledPayment{
		ID:                     scheduleID,
		UserID:                 userID,
		SenderAccountID:        account.ID,
		RecipientAccountNumber: req.RecipientAccountNumber,
		Amount:                 req.Amount,
		Type:                   req.Type,
		Frequency:              req.Frequency,
		ScheduledAt:            req.ScheduledAt,
		NextRunAt:              nextRunAt,
		Status:                 models.ScheduleStatusActive,
	}

	if err := s.scheduleRepo.CreateSchedule(ctx, sp); err != nil {
		return "", models.ErrServiceUnavailable
	}
	return scheduleID, nil
}

func (s *ScheduleService) CancelSchedule(ctx context.Context, scheduleID, userID string) error {
	schedule, err := s.scheduleRepo.GetScheduleByID(ctx, scheduleID)
	if err != nil {
		return models.ErrServiceUnavailable
	}
	if schedule == nil {
		return models.ErrNotFound
	}
	if schedule.UserID != userID {
		return models.ErrForbidden
	}
	if schedule.Status != models.ScheduleStatusActive {
		return models.ErrScheduleNotActive
	}

	ok, err := s.scheduleRepo.CancelSchedule(ctx, scheduleID, userID)
	if err != nil {
		return models.ErrServiceUnavailable
	}
	if !ok {
		return models.ErrNotFound
	}
	return nil
}

func (s *ScheduleService) ListSchedules(ctx context.Context, userID string) ([]*models.ScheduledPayment, error) {
	schedules, err := s.scheduleRepo.ListSchedulesByUser(ctx, userID)
	if err != nil {
		return nil, models.ErrServiceUnavailable
	}
	if schedules == nil {
		return []*models.ScheduledPayment{}, nil
	}
	return schedules, nil
}

// advanceNextRun computes the next execution time for a recurring schedule.
func (s *ScheduleService) advanceNextRun(from time.Time, frequency string) time.Time {
	switch frequency {
	case models.FreqDaily:
		return from.AddDate(0, 0, 1)
	case models.FreqWeekly:
		return from.AddDate(0, 0, 7)
	case models.FreqMonthly:
		return from.AddDate(0, 1, 0)
	}
	return from.AddDate(0, 0, 1)
}
