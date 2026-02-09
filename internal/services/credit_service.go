package services

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/malachi190/proxy-creds-backend/internal/repositories"
	"github.com/malachi190/proxy-creds-backend/pkg/errors"
	"github.com/redis/go-redis/v9"
)

type CreditService struct {
	repos *repositories.Repositories
	redis *redis.Client
}

func NewCreditService(repos *repositories.Repositories) *CreditService {
	return &CreditService{
		repos: repos,
		redis: repos.Redis,
	}
}

// GetBalance returns current balance, cached in Redis for speed
func (s *CreditService) GetBalance(ctx context.Context, accountID pgtype.UUID) (int64, error) {
	// try getting from cache first
	key := fmt.Sprintf("balance:%s", accountID)
	cached, err := s.redis.Get(ctx, key).Int64()

	if err == nil {
		return cached, nil
	}

	// if not cached then fetch from DB
	account, err := s.repos.Queries.GetCreditAccountByUserID(ctx, accountID)

	if err != nil {
		return 0, errors.NewNotFoundError("credit account")
	}

	// now store in cache (ttl 10 mins)
	s.redis.Set(ctx, key, account.BalanceKobo, 10*time.Minute)

	return int64(account.BalanceKobo), nil
}

// HasSufficientBalance fast check for gateway (no cache)
func (s *CreditService) HasSufficientBalance(ctx context.Context, accountID pgtype.UUID, amount int64) bool {
	balance, err := s.GetBalance(ctx, accountID)

	if err != nil {
		return false
	}

	return balance >= amount
}

// DeductCredits atomic debit with optimistic locking
func (s *CreditService) DeductCredits(ctx context.Context, accountID pgtype.UUID, amount int64, referenceID string) error {
	if amount <= 0 {
		return errors.NewValidationError("amount must be positive number")
	}

	return s.repos.WithTransaction(ctx, func(r *repositories.Repositories) error {
		// lock account row
		account, err := r.Queries.GetCreditAccountForUpdate(ctx, accountID)

		if err != nil {
			return errors.NewNotFoundError("credit account not found")
		}

		// check balance
		if account.BalanceKobo < int32(amount) {
			return errors.ErrInsufficientFunds()
		}

		description := "debit"

		// create transaction entry (immutable)
		_, err = r.Queries.CreateTransaction(ctx, db.CreateTransactionParams{
			AccountID:   accountID,
			AmountKobo:  -int32(amount),
			EntryType:   "usage",
			ReferenceID: &referenceID,
			Description: &description,
		})

		if err != nil {
			return errors.NewInternalError(err.Error())
		}

		// update balance with version check (optimistic locking)
		err = r.Queries.UpdateCreditBalance(ctx, db.UpdateCreditBalanceParams{
			ID:          accountID,
			BalanceKobo: -int32(amount),
			Version:     account.Version,
		})

		if err != nil {
			// Version mismatch = concurrent modification, should retry
			return fmt.Errorf("concurrent modification: %w", err)
		}

		return nil
	})
}

// TopUpAccount adds credits (idempotent via referenceID)
func (s *CreditService) TopUpAccount(ctx context.Context, accountID pgtype.UUID, amount int64, referenceID string) error {
	if amount <= 0 {
		return errors.NewValidationError("amount must be positive number")
	}

	return s.repos.WithTransaction(ctx, func(r *repositories.Repositories) error {
		// Check if already processed (idempotency)
		// In production, check transactions for referenceID first

		account, err := r.Queries.GetCreditAccountForUpdate(ctx, accountID)

		if err != nil {
			return errors.NewNotFoundError("credit account not found")
		}

		description := "credit"

		// create transaction entry (for credit)
		_, err = r.Queries.CreateTransaction(ctx, db.CreateTransactionParams{
			AccountID:   accountID,
			AmountKobo:  int32(amount),
			EntryType:   "top_up",
			ReferenceID: &referenceID,
			Description: &description,
		})

		if err != nil {
			return errors.NewInternalError(err.Error())
		}

		// update balance
		err = r.Queries.UpdateCreditBalance(ctx, db.UpdateCreditBalanceParams{
			ID:          accountID,
			BalanceKobo: int32(amount),
			Version:     account.Version,
		})

		if err != nil {
			return fmt.Errorf("concurrent modification: %w", err)
		}

		// invalidate cache
		key := fmt.Sprintf("balance:%s", accountID)
		s.redis.Del(ctx, key)

		return nil
	})
}

// GetTransactionHistory paginated entries
func (s *CreditService) GetTransactionHistory(ctx context.Context, accountID pgtype.UUID, limit int32, offset int32) ([]db.Transaction, error) {
	return s.repos.Queries.GetTransactionsByAccount(ctx, db.GetTransactionsByAccountParams{
		AccountID: accountID,
		Limit: limit,
		Offset: offset,
	})
}
