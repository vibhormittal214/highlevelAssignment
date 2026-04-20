package repository

import (
	"context"
	"errors"

	"github.com/bankflow/backend/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	CreateUser(ctx context.Context, tx pgx.Tx, user *models.User) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	GetUserByID(ctx context.Context, id string) (*models.User, error)
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{pool: pool}
}

func (r *userRepository) CreateUser(ctx context.Context, tx pgx.Tx, user *models.User) error {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	_, err := tx.Exec(ctx,
		`INSERT INTO users (id, full_name, email, password_hash, pan, aadhaar, signature)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		user.ID, user.FullName, user.Email, user.PasswordHash, user.PAN, user.Aadhaar, user.Signature,
	)
	return err
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var u models.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, password_hash, pan, aadhaar, signature, created_at
		 FROM users WHERE email = $1`,
		email,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.PAN, &u.Aadhaar, &u.Signature, &u.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) GetUserByID(ctx context.Context, id string) (*models.User, error) {
	ctx, cancel := WithTimeout(ctx)
	defer cancel()

	var u models.User
	err := r.pool.QueryRow(ctx,
		`SELECT id, full_name, email, password_hash, pan, aadhaar, signature, created_at
		 FROM users WHERE id = $1`,
		id,
	).Scan(&u.ID, &u.FullName, &u.Email, &u.PasswordHash, &u.PAN, &u.Aadhaar, &u.Signature, &u.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}
