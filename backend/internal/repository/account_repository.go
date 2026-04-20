package repository

import (
	"context"
	"errors"

	"github.com/bankflow/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AccountRepository interface {
	CreateAccount(ctx context.Context, tx pgx.Tx, account *models.Account) error
	GetAccountByUserID(ctx context.Context, userID string) (*models.Account, error)
	GetAccountByNumber(ctx context.Context, accountNumber string) (*models.Account, error)
	GetAccountByPAN(ctx context.Context, pan string) (*models.Account, error)
	UpdateBalance(ctx context.Context, tx pgx.Tx, accountID string, newBalance float64) error
	GetAccountByIDForUpdate(ctx context.Context, tx pgx.Tx, accountID string) (*models.Account, error)
}

type accountRepository struct {
	pool *pgxpool.Pool
}

func NewAccountRepository(pool *pgxpool.Pool) AccountRepository {
	return &accountRepository{pool: pool}
}

func (r *accountRepository) CreateAccount(ctx context.Context, tx pgx.Tx, account *models.Account) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx,
		`INSERT INTO accounts (id, user_id, account_number, balance, status)
		 VALUES ($1, $2, $3, $4, $5)`,
		account.ID, account.UserID, account.AccountNumber, account.Balance, account.Status,
	)
	return err
}

func (r *accountRepository) GetAccountByUserID(ctx context.Context, userID string) (*models.Account, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var a models.Account
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, account_number, balance, status, created_at, updated_at
		 FROM accounts WHERE user_id = $1`,
		userID,
	).Scan(&a.ID, &a.UserID, &a.AccountNumber, &a.Balance, &a.Status, &a.CreatedAt, &a.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepository) GetAccountByNumber(ctx context.Context, accountNumber string) (*models.Account, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var a models.Account
	err := r.pool.QueryRow(ctx,
		`SELECT id, user_id, account_number, balance, status, created_at, updated_at
		 FROM accounts WHERE account_number = $1`,
		accountNumber,
	).Scan(&a.ID, &a.UserID, &a.AccountNumber, &a.Balance, &a.Status, &a.CreatedAt, &a.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// GetAccountByPAN joins users and accounts to look up by PAN — used at signup for dormant/suspended check.
func (r *accountRepository) GetAccountByPAN(ctx context.Context, pan string) (*models.Account, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var a models.Account
	err := r.pool.QueryRow(ctx,
		`SELECT a.id, a.user_id, a.account_number, a.balance, a.status, a.created_at, a.updated_at
		 FROM accounts a
		 JOIN users u ON u.id = a.user_id
		 WHERE u.pan = $1`,
		pan,
	).Scan(&a.ID, &a.UserID, &a.AccountNumber, &a.Balance, &a.Status, &a.CreatedAt, &a.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *accountRepository) UpdateBalance(ctx context.Context, tx pgx.Tx, accountID string, newBalance float64) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx,
		`UPDATE accounts SET balance = $1, updated_at = NOW() WHERE id = $2`,
		newBalance, accountID,
	)
	return err
}

// GetAccountByIDForUpdate locks the row for the duration of the transaction.
func (r *accountRepository) GetAccountByIDForUpdate(ctx context.Context, tx pgx.Tx, accountID string) (*models.Account, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var a models.Account
	err := tx.QueryRow(ctx,
		`SELECT id, user_id, account_number, balance, status, created_at, updated_at
		 FROM accounts WHERE id = $1 FOR UPDATE`,
		accountID,
	).Scan(&a.ID, &a.UserID, &a.AccountNumber, &a.Balance, &a.Status, &a.CreatedAt, &a.UpdatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}
