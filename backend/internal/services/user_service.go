package services

import (
	"context"
	"fmt"
	"math/rand"
	"regexp"
	"strings"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

type UserService struct {
	pool        *pgxpool.Pool
	userRepo    repository.UserRepository
	accountRepo repository.AccountRepository
	authService *AuthService
}

func NewUserService(pool *pgxpool.Pool, userRepo repository.UserRepository, accountRepo repository.AccountRepository, authService *AuthService) *UserService {
	return &UserService{
		pool:        pool,
		userRepo:    userRepo,
		accountRepo: accountRepo,
		authService: authService,
	}
}

type SignupResult struct {
	AccountNumber string
	Session       *models.Session
}

func (s *UserService) validateSignup(req *models.SignupRequest) *models.AppError {
	req.FullName = strings.TrimSpace(req.FullName)
	req.Email = strings.TrimSpace(req.Email)
	req.PAN = strings.TrimSpace(req.PAN)
	req.Aadhaar = strings.TrimSpace(req.Aadhaar)
	req.Signature = strings.TrimSpace(req.Signature)

	if req.FullName == "" {
		return models.NewAppError("INVALID_INPUT", "Full name is required.", 422)
	}
	if !emailRegex.MatchString(req.Email) {
		return models.NewAppError("INVALID_INPUT", "A valid email address is required.", 422)
	}
	if len(req.Password) < 8 {
		return models.NewAppError("INVALID_INPUT", "Password must be at least 8 characters.", 422)
	}
	if req.PAN == "" {
		return models.NewAppError("INVALID_INPUT", "PAN number is required.", 422)
	}
	if req.Aadhaar == "" {
		return models.NewAppError("INVALID_INPUT", "Aadhaar number is required.", 422)
	}
	if req.Signature == "" {
		return models.NewAppError("INVALID_INPUT", "Signature is required.", 422)
	}
	return nil
}

// generateAccountNumber creates a random 12-digit zero-padded account number.
func generateAccountNumber() string {
	n := rand.Int63n(1_000_000_000_000)
	return fmt.Sprintf("%012d", n)
}

func (s *UserService) Signup(ctx context.Context, req *models.SignupRequest) (*SignupResult, error) {
	if appErr := s.validateSignup(req); appErr != nil {
		return nil, appErr
	}

	// Block dormant/suspended accounts from digital re-registration.
	existing, err := s.accountRepo.GetAccountByPAN(ctx, req.PAN)
	if err != nil {
		return nil, models.ErrServiceUnavailable
	}
	if existing != nil && (existing.Status == models.StatusDormant || existing.Status == models.StatusSuspended) {
		return nil, models.ErrAccountRestricted
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), 12)
	if err != nil {
		return nil, models.ErrServiceUnavailable
	}

	// Retry up to 5 times to handle the astronomically rare account_number collision.
	for attempt := 0; attempt < 5; attempt++ {
		userID := uuid.New().String()
		accountID := uuid.New().String()
		accountNumber := generateAccountNumber()

		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return nil, models.ErrServiceUnavailable
		}

		user := &models.User{
			ID:           userID,
			FullName:     req.FullName,
			Email:        req.Email,
			PasswordHash: string(hash),
			PAN:          req.PAN,
			Aadhaar:      req.Aadhaar,
			Signature:    req.Signature,
		}

		if err := s.userRepo.CreateUser(ctx, tx, user); err != nil {
			tx.Rollback(ctx)
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
				if strings.Contains(pgErr.ConstraintName, "email") {
					return nil, models.ErrEmailTaken
				}
				if strings.Contains(pgErr.ConstraintName, "pan") {
					return nil, models.ErrPANTaken
				}
			}
			return nil, models.ErrServiceUnavailable
		}

		account := &models.Account{
			ID:            accountID,
			UserID:        userID,
			AccountNumber: accountNumber,
			Balance:       0,
			Status:        models.StatusActive,
		}

		if err := s.accountRepo.CreateAccount(ctx, tx, account); err != nil {
			tx.Rollback(ctx)
			if pgErr, ok := err.(*pgconn.PgError); ok && pgErr.Code == "23505" {
				continue // account_number collision — retry with new values
			}
			return nil, models.ErrServiceUnavailable
		}

		if err := tx.Commit(ctx); err != nil {
			return nil, models.ErrServiceUnavailable
		}

		// Auto-login after successful signup.
		session, loginErr := s.authService.Login(ctx, req.Email, req.Password)
		if loginErr != nil {
			return &SignupResult{AccountNumber: accountNumber}, nil
		}
		return &SignupResult{AccountNumber: accountNumber, Session: session}, nil
	}

	return nil, models.ErrServiceUnavailable
}
