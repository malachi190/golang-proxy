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
	stripe *StripeService
	repos *repositories.Repositories
	redis *redis.Client
}

func NewCreditService(repos *repositories.Repositories) *CreditService {
	return &CreditService{
		repos: repos,
		redis: repos.Redis,
	}
}

// GetBalance returns current credit balance, cached in Redis for speed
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
	s.redis.Set(ctx, key, account.CreditBalance, 10*time.Minute)

	return int64(account.CreditBalance), nil
}

// HasSufficientBalance fast check for gateway (no cache)
func (s *CreditService) HasSufficientBalance(ctx context.Context, accountID pgtype.UUID, amount int64) bool {
	balance, err := s.GetBalance(ctx, accountID)

	if err != nil {
		return false
	}

	// calculate credits
	credits := s.stripe.CalculateCredits(amount)

	return balance >= credits
}

// DeductCredits atomic debit with optimistic locking
func (s *CreditService) DeductCredits(ctx context.Context, accountID pgtype.UUID, amount int64, credits int32, referenceID string) error {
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
		if account.CreditBalance < int32(credits) {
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
			ID:            accountID,
			CreditBalance: -int32(credits),
			Version:       account.Version,
		})

		if err != nil {
			// Version mismatch = concurrent modification, should retry
			return fmt.Errorf("concurrent modification: %w", err)
		}

		return nil
	})
}

// TopUpAccount adds credits (idempotent via referenceID)
func (s *CreditService) TopUpAccount(ctx context.Context, accountID pgtype.UUID, amount int64, credits int32, referenceID string) error {
	if amount <= 0 {
		return errors.NewValidationError("amount must be positive number")
	}

	return s.repos.WithTransaction(ctx, func(r *repositories.Repositories) error {
		// Check if already processed (idempotency)
		exists, _ := s.repos.Queries.GetTransactionByReference(ctx, &referenceID)

		if exists.ID.Valid {
			return nil
		}

		// In production, check transactions for referenceID first
		account, err := r.Queries.GetCreditAccountForUpdate(ctx, accountID)

		if err != nil {
			return errors.NewNotFoundError("credit account")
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
			ID:            accountID,
			CreditBalance: int32(credits),
			Version:       account.Version,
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
		Limit:     limit,
		Offset:    offset,
	})
}

// Webhook methods
func (s *CreditService) IsWebhookProcessed(ctx context.Context, eventID string) (bool, error) {
	return s.repos.Queries.IsWebhookProcessed(ctx, eventID)
}

func (s *CreditService) CreateWebhookRecord(ctx context.Context, eventID, provider, eventType string) error {
	_, err := s.repos.Queries.CreateWebhookEvent(ctx, db.CreateWebhookEventParams{
		Provider:  provider,
		EventID:   eventID,
		EventType: eventID,
	})

	return err
}
