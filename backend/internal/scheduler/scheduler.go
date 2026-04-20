package scheduler

import (
	"context"
	"log/slog"

	"github.com/bankflow/backend/internal/services"
	"github.com/robfig/cron/v3"
)

type Scheduler struct {
	cron             *cron.Cron
	schedulerService *services.SchedulerService
	ctx              context.Context
}

func New(ctx context.Context, schedulerService *services.SchedulerService, interval string) *Scheduler {
	c := cron.New()
	return &Scheduler{
		cron:             c,
		schedulerService: schedulerService,
		ctx:              ctx,
	}
}

func (s *Scheduler) Start() {
	// Run every minute.
	_, err := s.cron.AddFunc("*/1 * * * *", func() {
		slog.Info("scheduler: polling for due payments")
		s.schedulerService.ExecuteDueSchedules(s.ctx)
	})
	if err != nil {
		slog.Error("scheduler: failed to register cron job", "error", err)
		return
	}
	s.cron.Start()
	slog.Info("scheduler: started")
}

func (s *Scheduler) Stop() {
	ctx := s.cron.Stop()
	<-ctx.Done()
	slog.Info("scheduler: stopped")
}
