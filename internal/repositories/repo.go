package repositories

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/malachi190/proxy-creds-backend/internal/config"
	"github.com/malachi190/proxy-creds-backend/internal/database/db"
	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

type Repositories struct {
	Queries *db.Queries
	DB      db.DBTX
	Redis   *redis.Client
	Logger  zerolog.Logger
	Config  *config.Config
}

func New(dbConn db.DBTX, redis *redis.Client, log zerolog.Logger, cfg *config.Config) *Repositories {
	return &Repositories{
		Queries: db.New(dbConn),
		DB:      dbConn,
		Redis:   redis,
		Logger:  log,
		Config:  cfg,
	}
}

// WithTransaction executes operations atomically
func (r *Repositories) WithTransaction(ctx context.Context, fn func(*Repositories) error) error {
	_, ok := r.DB.(pgx.Tx) // check if already in transaction

	if ok {
		return fn(r) // already in transaction, run
	}

	// need to start transaction
	dbPool, ok := r.DB.(*pgxpool.Pool)

	if !ok {
		return fmt.Errorf("cannot start transacton, DB is not a pool")
	}

	tx, err := dbPool.Begin(ctx)

	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	// create new repo instance with transaction
	txRepo := &Repositories{
		DB:      tx,
		Queries: db.New(tx),
		Redis:   r.Redis,
		Logger:  r.Logger,
	}

	if err := fn(txRepo); err != nil {
		return err // rollback in defer
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
