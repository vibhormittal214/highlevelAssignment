package services

import (
	"context"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"time"

	"github.com/bankflow/backend/internal/models"
	"github.com/bankflow/backend/internal/repository"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TransactionService struct {
	pool         *pgxpool.Pool
	accountRepo  repository.AccountRepository
	txRepo       repository.TransactionRepository
	auditRepo    repository.AuditRepository
	impsLimit    float64
	transferFloor float64 // minimum balance that must remain after any transfer (default 0)
}

func NewTransactionService(
	pool *pgxpool.Pool,
	accountRepo repository.AccountRepository,
	txRepo repository.TransactionRepository,
	auditRepo repository.AuditRepository,
	impsLimit float64,
) *TransactionService {
	return &TransactionService{
		pool:          pool,
		accountRepo:   accountRepo,
		txRepo:        txRepo,
		auditRepo:     auditRepo,
		impsLimit:     impsLimit,
		transferFloor: 0, // accounts may never drop below ₹0; override via SetFloor if needed
	}
}

// SetFloor configures the minimum balance floor enforced on every transfer debit.
func (s *TransactionService) SetFloor(floor float64) {
	s.transferFloor = floor
}

// retrySerializable runs fn inside a SERIALIZABLE transaction, retrying on PostgreSQL
// error code 40001 (serialization_failure) up to maxAttempts times.
//
// Each retry sleeps for base[attempt] + random jitter (0–50% of base). The jitter is
// critical when multiple goroutines retry concurrently from the same account: without it
// every goroutine wakes at the same time and re-collides, exhausting retries quickly.
// With jitter the wake-up times spread apart so each round only has one collision instead
// of N.
//
// On every retry path the function returns models.ErrSerializationFailure (an *AppError),
// never a raw *pgconn.PgError. This matters because the HTTP handler distinguishes
// *AppError from unknown errors: an unknown error becomes a 500 with no body, which the
// frontend treats as success (no error code to match against).
func (s *TransactionService) retrySerializable(ctx context.Context, fn func(pgx.Tx) error) error {
	const maxAttempts = 5
	base := []time.Duration{
		50 * time.Millisecond,
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
	}

	isSerialErr := func(e error) bool {
		var pgErr *pgconn.PgError
		return errors.As(e, &pgErr) && pgErr.Code == "40001"
	}

	jitteredSleep := func(attempt int) {
		d := base[attempt]
		time.Sleep(d + time.Duration(rand.Intn(int(d/2)+1)))
	}

	for attempt := 0; attempt < maxAttempts; attempt++ {
		tx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.Serializable})
		if err != nil {
			return models.ErrServiceUnavailable
		}

		err = fn(tx)
		if err == nil {
			if commitErr := tx.Commit(ctx); commitErr != nil {
				tx.Rollback(ctx)
				if isSerialErr(commitErr) {
					if attempt < maxAttempts-1 {
						jitteredSleep(attempt)
						continue
					}
					return models.ErrSerializationFailure
				}
				return models.ErrServiceUnavailable
			}
			return nil
		}

		tx.Rollback(ctx)

		if isSerialErr(err) {
			if attempt < maxAttempts-1 {
				jitteredSleep(attempt)
				continue
			}
			// Always return a typed AppError — never a raw pgconn error.
			return models.ErrSerializationFailure
		}
		return err // non-retryable (INSUFFICIENT_FUNDS, ACCOUNT_INACTIVE, etc.)
	}
	return models.ErrSerializationFailure
}

// validateAmount ensures amount > 0 with at most 2 decimal places.
func validateAmount(amount float64) error {
	if amount <= 0 {
		return models.ErrInvalidAmount
	}
	rounded := math.Round(amount*100) / 100
	if math.Abs(rounded-amount) > 1e-9 {
		return models.ErrInvalidAmount
	}
	return nil
}

func (s *TransactionService) Deposit(ctx context.Context, accountID string, amount float64) (string, error) {
	if err := validateAmount(amount); err != nil {
		return "", err
	}

	txID := uuid.New().String()
	var txErr error

	txErr = s.retrySerializable(ctx, func(tx pgx.Tx) error {
		account, err := s.accountRepo.GetAccountByIDForUpdate(ctx, tx, accountID)
		if err != nil || account == nil {
			return models.ErrServiceUnavailable
		}
		if account.Status != models.StatusActive {
			return models.ErrAccountInactive
		}

		newBalance := account.Balance + amount
		if err := s.accountRepo.UpdateBalance(ctx, tx, accountID, newBalance); err != nil {
			return err
		}

		t := &models.Transaction{
			ID:                 txID,
			Type:               models.TypeDeposit,
			RecipientAccountID: &accountID,
			Amount:             amount,
			Status:             models.TxStatusSuccess,
		}
		if err := s.txRepo.CreateTransaction(ctx, tx, t); err != nil {
			return err
		}

		amt := amount
		return s.auditRepo.CreateAuditLogTx(ctx, tx, &models.AuditEntry{
			OperationType:      models.OpDeposit,
			InitiatorAccountID: &accountID,
			Amount:             &amt,
			Outcome:            models.OutcomeSuccess,
		})
	})

	if txErr != nil {
		amt := amount
		reason := txErr.Error()
		_ = s.auditRepo.CreateAuditLog(ctx, &models.AuditEntry{
			OperationType:      models.OpDeposit,
			InitiatorAccountID: &accountID,
			Amount:             &amt,
			Outcome:            models.OutcomeFailure,
			FailureReason:      &reason,
		})
		return "", txErr
	}

	return txID, nil
}

func (s *TransactionService) Withdraw(ctx context.Context, accountID string, amount float64) (string, error) {
	if err := validateAmount(amount); err != nil {
		return "", err
	}

	txID := uuid.New().String()
	var txErr error

	txErr = s.retrySerializable(ctx, func(tx pgx.Tx) error {
		account, err := s.accountRepo.GetAccountByIDForUpdate(ctx, tx, accountID)
		if err != nil || account == nil {
			return models.ErrServiceUnavailable
		}
		if account.Status != models.StatusActive {
			return models.ErrAccountInactive
		}
		if account.Balance < amount {
			return models.ErrInsufficientFunds
		}

		newBalance := account.Balance - amount
		if err := s.accountRepo.UpdateBalance(ctx, tx, accountID, newBalance); err != nil {
			return err
		}

		t := &models.Transaction{
			ID:              txID,
			Type:            models.TypeWithdrawal,
			SenderAccountID: &accountID,
			Amount:          amount,
			Status:          models.TxStatusSuccess,
		}
		if err := s.txRepo.CreateTransaction(ctx, tx, t); err != nil {
			return err
		}

		amt := amount
		return s.auditRepo.CreateAuditLogTx(ctx, tx, &models.AuditEntry{
			OperationType:      models.OpWithdrawal,
			InitiatorAccountID: &accountID,
			Amount:             &amt,
			Outcome:            models.OutcomeSuccess,
		})
	})

	if txErr != nil {
		amt := amount
		reason := txErr.Error()
		_ = s.auditRepo.CreateAuditLog(ctx, &models.AuditEntry{
			OperationType:      models.OpWithdrawal,
			InitiatorAccountID: &accountID,
			Amount:             &amt,
			Outcome:            models.OutcomeFailure,
			FailureReason:      &reason,
		})
		return "", txErr
	}

	return txID, nil
}

// Transfer debits the sender and credits the recipient atomically.
//
// Isolation: READ COMMITTED with SELECT … FOR UPDATE on both accounts.
// Both rows are locked in ascending UUID order before any read, so concurrent
// transfers queue up rather than aborting each other. There are no serialization
// failures: when T2 waits for T1's lock and then acquires it, it sees T1's
// committed balance and proceeds correctly.
//
// Limits enforced inside the locked transaction:
//   - Sender balance must not drop below s.transferFloor (default ₹0).
//   - Per-transaction cap: amount <= impsLimit.
//   - Daily receiving cap: recipient's total successful inbound transfers today
//     plus this amount must not exceed impsLimit (₹2,00,000 by default).
func (s *TransactionService) Transfer(ctx context.Context, senderAccountID, recipientAccountNumber string, amount float64) (string, error) {
	if err := validateAmount(amount); err != nil {
		return "", err
	}
	if amount > s.impsLimit {
		return "", models.ErrLimitExceeded
	}

	// Resolve recipient account number → ID outside the transaction (read-only lookup).
	recipientSnap, err := s.accountRepo.GetAccountByNumber(ctx, recipientAccountNumber)
	if err != nil {
		return "", models.ErrServiceUnavailable
	}
	if recipientSnap == nil {
		return "", models.ErrAccountNotFound
	}
	if recipientSnap.ID == senderAccountID {
		return "", models.ErrSelfTransfer
	}
	recipientID := recipientSnap.ID

	txID := uuid.New().String()
	var txErr error

	// Use READ COMMITTED so that each statement sees the latest committed data.
	// Paired with FOR UPDATE locks this gives us serialised balance updates
	// without SERIALIZABLE's false-conflict aborts.
	pgTx, err := s.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted})
	if err != nil {
		return "", models.ErrServiceUnavailable
	}

	txErr = func() error {
		// Lock both accounts in ascending UUID order — prevents A→B / B→A deadlocks.
		first, second := senderAccountID, recipientID
		if senderAccountID > recipientID {
			first, second = recipientID, senderAccountID
		}
		acc1, err := s.accountRepo.GetAccountByIDForUpdate(ctx, pgTx, first)
		if err != nil || acc1 == nil {
			return models.ErrServiceUnavailable
		}
		acc2, err := s.accountRepo.GetAccountByIDForUpdate(ctx, pgTx, second)
		if err != nil || acc2 == nil {
			return models.ErrServiceUnavailable
		}

		var sender, recipient *models.Account
		if first == senderAccountID {
			sender, recipient = acc1, acc2
		} else {
			sender, recipient = acc2, acc1
		}

		// Validate with freshly-locked values.
		if sender.Status != models.StatusActive {
			return models.ErrAccountInactive
		}
		if sender.Balance-amount < s.transferFloor {
			return models.ErrInsufficientFunds
		}
		if recipient.Status != models.StatusActive {
			return models.ErrAccountInactive
		}

		// Daily limit: this sender must not exceed impsLimit total to this specific recipient today.
		sentToday, err := s.txRepo.GetDailyTransferredToPair(ctx, pgTx, senderAccountID, recipientID)
		if err != nil {
			return models.ErrServiceUnavailable
		}
		if sentToday+amount > s.impsLimit {
			return models.ErrDailyLimitExceeded
		}

		if err := s.accountRepo.UpdateBalance(ctx, pgTx, sender.ID, sender.Balance-amount); err != nil {
			return err
		}
		if err := s.accountRepo.UpdateBalance(ctx, pgTx, recipient.ID, recipient.Balance+amount); err != nil {
			return err
		}

		// One record per transfer — both sender and recipient see it because
		// ListTransactionsByAccount queries WHERE sender_account_id=$1 OR recipient_account_id=$1.
		// Two records would double-count the amount in the daily receiving limit query.
		t := &models.Transaction{
			ID:                 txID,
			Type:               models.TypeIMPS,
			SenderAccountID:    &senderAccountID,
			RecipientAccountID: &recipientID,
			Amount:             amount,
			Status:             models.TxStatusSuccess,
		}
		if err := s.txRepo.CreateTransaction(ctx, pgTx, t); err != nil {
			return err
		}

		amt := amount
		return s.auditRepo.CreateAuditLogTx(ctx, pgTx, &models.AuditEntry{
			OperationType:      models.OpTransfer,
			InitiatorAccountID: &senderAccountID,
			TargetAccountID:    &recipientID,
			Amount:             &amt,
			Outcome:            models.OutcomeSuccess,
		})
	}()

	if txErr != nil {
		pgTx.Rollback(ctx)

		reason := fmt.Sprintf("%v", txErr)
		_ = s.txRepo.RecordFailedTransaction(ctx, &models.Transaction{
			ID:                 txID,
			Type:               models.TypeIMPS,
			SenderAccountID:    &senderAccountID,
			RecipientAccountID: &recipientID,
			Amount:             amount,
			Status:             models.TxStatusFailed,
			FailureReason:      &reason,
		})
		amt := amount
		_ = s.auditRepo.CreateAuditLog(ctx, &models.AuditEntry{
			OperationType:      models.OpTransfer,
			InitiatorAccountID: &senderAccountID,
			TargetAccountID:    &recipientID,
			Amount:             &amt,
			Outcome:            models.OutcomeFailure,
			FailureReason:      &reason,
		})
		return "", txErr
	}

	if err := pgTx.Commit(ctx); err != nil {
		pgTx.Rollback(ctx)
		return "", models.ErrServiceUnavailable
	}
	return txID, nil
}

// ReverseTransfer undoes a completed IMPS transfer: credits the original sender and debits the
// original recipient for the same amount, then marks the original transaction as reversed.
//
// Idempotency: enforced at two layers —
//  1. The `reversed` flag on the original transaction is re-read under a FOR UPDATE lock inside
//     the SERIALIZABLE transaction, so concurrent reversal attempts serialize and the second one
//     sees reversed=true and aborts.
//  2. A UNIQUE INDEX on transactions(reversal_of) means the database will reject a second INSERT
//     with the same original transaction ID even if the application-level check is somehow bypassed.
//
// Only the account that initiated the original transfer may reverse it, and only once.
func (s *TransactionService) ReverseTransfer(ctx context.Context, callerAccountID, txID string) (string, error) {
	orig, err := s.txRepo.GetTransactionByID(ctx, txID)
	if err != nil {
		return "", models.ErrServiceUnavailable
	}
	if orig == nil {
		return "", models.ErrNotFound
	}
	// Only successful outbound IMPS transfers; reversals of reversals are not permitted.
	if orig.Type != models.TypeIMPS || orig.Status != models.TxStatusSuccess || orig.ReversalOf != nil {
		return "", models.ErrNotReversible
	}
	if orig.SenderAccountID == nil || *orig.SenderAccountID != callerAccountID {
		return "", models.ErrNotReversible
	}
	if orig.Reversed {
		return "", models.ErrAlreadyReversed
	}
	if orig.RecipientAccountID == nil {
		return "", models.ErrServiceUnavailable
	}

	senderID := *orig.SenderAccountID
	recipientID := *orig.RecipientAccountID
	reversalID := uuid.New().String()
	txIDCopy := txID

	txErr := s.retrySerializable(ctx, func(tx pgx.Tx) error {
		// Re-read under row lock — TOCTOU guard.
		locked, err := s.txRepo.GetTransactionByIDForUpdate(ctx, tx, txID)
		if err != nil || locked == nil {
			return models.ErrServiceUnavailable
		}
		if locked.Reversed {
			return models.ErrAlreadyReversed
		}

		// Lock both accounts in ascending UUID order to prevent deadlocks with concurrent transfers.
		first, second := senderID, recipientID
		if senderID > recipientID {
			first, second = recipientID, senderID
		}
		acc1, err := s.accountRepo.GetAccountByIDForUpdate(ctx, tx, first)
		if err != nil || acc1 == nil {
			return models.ErrServiceUnavailable
		}
		acc2, err := s.accountRepo.GetAccountByIDForUpdate(ctx, tx, second)
		if err != nil || acc2 == nil {
			return models.ErrServiceUnavailable
		}

		var senderAcc, recipientAcc *models.Account
		if first == senderID {
			senderAcc, recipientAcc = acc1, acc2
		} else {
			senderAcc, recipientAcc = acc2, acc1
		}

		// Recipient must have enough balance to give back.
		if recipientAcc.Balance < orig.Amount {
			return models.ErrInsufficientFunds
		}

		if err := s.accountRepo.UpdateBalance(ctx, tx, recipientAcc.ID, recipientAcc.Balance-orig.Amount); err != nil {
			return err
		}
		if err := s.accountRepo.UpdateBalance(ctx, tx, senderAcc.ID, senderAcc.Balance+orig.Amount); err != nil {
			return err
		}
		if err := s.txRepo.MarkTransactionReversed(ctx, tx, txID); err != nil {
			return err
		}

		// Insert reversal record. The UNIQUE INDEX on reversal_of catches any race that slips
		// through the application-level checks above.
		reversalTx := &models.Transaction{
			ID:                 reversalID,
			Type:               models.TypeIMPS,
			SenderAccountID:    &recipientID,
			RecipientAccountID: &senderID,
			Amount:             orig.Amount,
			Status:             models.TxStatusSuccess,
			ReversalOf:         &txIDCopy,
		}
		if err := s.txRepo.CreateTransaction(ctx, tx, reversalTx); err != nil {
			// Unique constraint violation means another reversal committed first.
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return models.ErrAlreadyReversed
			}
			return err
		}

		amt := orig.Amount
		return s.auditRepo.CreateAuditLogTx(ctx, tx, &models.AuditEntry{
			OperationType:      models.OpReversal,
			InitiatorAccountID: &senderID,
			TargetAccountID:    &recipientID,
			Amount:             &amt,
			Outcome:            models.OutcomeSuccess,
		})
	})

	if txErr != nil {
		amt := orig.Amount
		reason := txErr.Error()
		_ = s.auditRepo.CreateAuditLog(ctx, &models.AuditEntry{
			OperationType:      models.OpReversal,
			InitiatorAccountID: &senderID,
			TargetAccountID:    &recipientID,
			Amount:             &amt,
			Outcome:            models.OutcomeFailure,
			FailureReason:      &reason,
		})
		return "", txErr
	}

	return reversalID, nil
}
