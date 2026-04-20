package services

import (
	"context"
	"fmt"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
)

type AccountService struct {
	accountRepo repository.AccountRepository
	userRepo    repository.UserRepository
	txRepo      repository.TransactionRepository
}

func NewAccountService(accountRepo repository.AccountRepository, userRepo repository.UserRepository, txRepo repository.TransactionRepository) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
		userRepo:    userRepo,
		txRepo:      txRepo,
	}
}

func (s *AccountService) GetAccountDetails(ctx context.Context, userID string) (*models.AccountMeResponse, error) {
	account, err := s.accountRepo.GetAccountByUserID(ctx, userID)
	if err != nil || account == nil {
		return nil, models.ErrNotFound
	}

	user, err := s.userRepo.GetUserByID(ctx, userID)
	if err != nil || user == nil {
		return nil, models.ErrNotFound
	}

	return &models.AccountMeResponse{
		AccountID:     account.ID,
		AccountNumber: account.AccountNumber,
		Balance:       fmt.Sprintf("%.2f", account.Balance),
		FullName:      user.FullName,
		Status:        account.Status,
	}, nil
}

func (s *AccountService) GetTransactionHistory(ctx context.Context, accountID string, page, limit int) ([]*models.Transaction, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	txns, total, err := s.txRepo.ListTransactionsByAccount(ctx, accountID, limit, offset)
	if err != nil {
		return nil, 0, models.ErrServiceUnavailable
	}
	if txns == nil {
		return []*models.Transaction{}, total, nil
	}
	return txns, total, nil
}
