package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bankflow/backend/internal/handlers"
	"github.com/bankflow/backend/internal/repository"
	"github.com/bankflow/backend/internal/scheduler"
	"github.com/bankflow/backend/internal/services"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env if present (ignored in Docker where env vars are injected directly).
	_ = godotenv.Load()

	// ---- Required configuration ----
	dbURL := mustEnv("DATABASE_URL")
	sessionSecret := mustEnv("SESSION_SECRET")
	_ = sessionSecret // used to confirm it is set; not used directly in v1 token generation

	// ---- Optional configuration with defaults ----
	port := envOrDefault("PORT", "8080")
	impsLimitStr := envOrDefault("IMPS_LIMIT_INR", "200000")
	sessionTTLStr := envOrDefault("SESSION_TTL_HOURS", "24")

	impsLimit, err := strconv.ParseFloat(impsLimitStr, 64)
	if err != nil {
		slog.Error("invalid IMPS_LIMIT_INR", "value", impsLimitStr)
		os.Exit(1)
	}

	sessionTTL, err := strconv.Atoi(sessionTTLStr)
	if err != nil {
		slog.Error("invalid SESSION_TTL_HOURS", "value", sessionTTLStr)
		os.Exit(1)
	}

	schedulerInterval := envOrDefault("SCHEDULER_INTERVAL", "1m")
	_ = schedulerInterval // used for documentation; cron job is hardcoded to 1 min per spec

	slog.Info("NexVault starting",
		"port", port,
		"imps_limit", impsLimit,
		"session_ttl_hours", sessionTTL,
	)

	// ---- Database pool ----
	pool, err := repository.NewPool(dbURL)
	if err != nil {
		slog.Error("failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer pool.Close()
	slog.Info("database connected")

	if err := repository.Migrate(pool); err != nil {
		slog.Error("migration failed", "error", err)
		os.Exit(1)
	}
	slog.Info("migrations applied")

	// ---- Repositories ----
	userRepo := repository.NewUserRepository(pool)
	accountRepo := repository.NewAccountRepository(pool)
	txRepo := repository.NewTransactionRepository(pool)
	auditRepo := repository.NewAuditRepository(pool)
	sessionRepo := repository.NewSessionRepository(pool)
	scheduleRepo := repository.NewScheduleRepository(pool)

	// ---- Services ----
	authSvc := services.NewAuthService(userRepo, sessionRepo, sessionTTL)
	userSvc := services.NewUserService(pool, userRepo, accountRepo, authSvc)
	txSvc := services.NewTransactionService(pool, accountRepo, txRepo, auditRepo, impsLimit)
	accountSvc := services.NewAccountService(accountRepo, userRepo, txRepo)
	scheduleSvc := services.NewScheduleService(scheduleRepo, accountRepo)
	schedulerSvc := services.NewSchedulerService(pool, scheduleRepo, txSvc, scheduleSvc)

	// ---- Handlers ----
	authHandler := handlers.NewAuthHandler(userSvc, authSvc, sessionTTL)
	accountHandler := handlers.NewAccountHandler(accountSvc)
	txHandler := handlers.NewTransactionHandler(txSvc, accountSvc)
	scheduleHandler := handlers.NewScheduleHandler(scheduleSvc)

	h := &handlers.Handlers{
		Auth:        authHandler,
		Account:     accountHandler,
		Transaction: txHandler,
		Schedule:    scheduleHandler,
	}

	// ---- Router ----
	router := handlers.NewRouter(h, sessionRepo)

	// ---- HTTP server ----
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      router,
		WriteTimeout: 10 * time.Second,
		ReadTimeout:  5 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// ---- Background goroutines ----
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Session cleanup: run hourly.
	go func() {
		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				if err := sessionRepo.DeleteExpiredSessions(context.Background()); err != nil {
					slog.Warn("session cleanup error", "error", err)
				} else {
					slog.Info("session cleanup: expired sessions removed")
				}
			case <-ctx.Done():
				return
			}
		}
	}()

	// Scheduler.
	sched := scheduler.New(ctx, schedulerSvc, schedulerInterval)
	sched.Start()

	// ---- Graceful shutdown ----
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		slog.Info("server listening", "addr", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	<-quit
	slog.Info("shutting down server...")

	cancel()
	sched.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("server forced shutdown", "error", err)
	}
	slog.Info("server stopped")
}

func mustEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		slog.Error("required environment variable not set", "key", key)
		os.Exit(1)
	}
	return val
}

func envOrDefault(key, def string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return def
}
