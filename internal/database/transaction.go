package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
)

// WithTransaction executes a function within a database transaction
func (p *Postgres) WithTransaction(ctx context.Context, fn func(*db.Queries) error) error {
	tx, err := p.Pool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	q := db.New(tx)

	if err := fn(q); err != nil {
		return err // rollback happens in defer
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// Helper for repo to access raw transactions if needed
type TxKey struct{}

// Extract transaction from context (for passing through service layers)
func TxFromContext(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(TxKey{}).(pgx.Tx)
	return tx, ok
}

// Add transaction to context
func ContextWithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, TxKey{}, tx)
}
