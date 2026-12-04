package db

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	sqlc "github.com/satriaimaniar/lumbung/internal/platform/db/sqlc"
)

// NewPool creates a configured pgxpool.Pool and verifies database connectivity.
func NewPool(ctx context.Context, connString string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.MaxConns = 25
	cfg.MinConns = 2

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return pool, nil
}

// WithTx executes fn inside a PostgreSQL transaction.
func WithTx(ctx context.Context, pool *pgxpool.Pool, fn func(pgx.Tx, *sqlc.Queries) error) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer func() {
		_ = tx.Rollback(ctx)
	}()

	q := sqlc.New(tx)
	if err := fn(tx, q); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}
	return nil
}

// WithUserTx executes fn inside a transaction with app.current_user_id set locally.
func WithUserTx(ctx context.Context, pool *pgxpool.Pool, userID uuid.UUID, fn func(pgx.Tx, *sqlc.Queries) error) error {
	return WithTx(ctx, pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_user_id', $1, true)", userID.String()); err != nil {
			return fmt.Errorf("set app.current_user_id: %w", err)
		}
		return fn(tx, q)
	})
}

// WithFarmTx executes fn inside a transaction with both app.current_user_id
// and app.current_farm_id set locally (D-013).
func WithFarmTx(ctx context.Context, pool *pgxpool.Pool, userID, farmID uuid.UUID, fn func(pgx.Tx, *sqlc.Queries) error) error {
	return WithTx(ctx, pool, func(tx pgx.Tx, q *sqlc.Queries) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_user_id', $1, true)", userID.String()); err != nil {
			return fmt.Errorf("set app.current_user_id: %w", err)
		}
		if _, err := tx.Exec(ctx, "SELECT set_config('app.current_farm_id', $1, true)", farmID.String()); err != nil {
			return fmt.Errorf("set app.current_farm_id: %w", err)
		}
		return fn(tx, q)
	})
}
