package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Idempotency struct {
	pool *pgxpool.Pool
}

func NewIdempotency(pool *pgxpool.Pool) Idempotency {
	return Idempotency{
		pool: pool,
	}
}

const saveIdempotencyKeyQuery = `
INSERT INTO idempotency (key, operation, result, created_at)
VALUES ($1, $2, $3, NOW())
`

func (r Idempotency) Save(ctx context.Context, key string, operation string, result string) error {
	err := r.DeleteOldKeys(ctx)
	if err != nil {
		return fmt.Errorf("delete old idempotency keys: %w", err)
	}
	_, err = r.pool.Exec(ctx, saveIdempotencyKeyQuery, key, operation, result)
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	return nil
}

const getIdempotencyKeyQuery = `
SELECT result FROM idempotency WHERE key = $1 AND operation = $2
`

func (r Idempotency) Get(ctx context.Context, key string, operation string) (*string, error) {
	err := r.DeleteOldKeys(ctx)
	if err != nil {
		return nil, fmt.Errorf("delete old idempotency keys: %w", err)
	}
	var result *string
	err = r.pool.QueryRow(ctx, getIdempotencyKeyQuery, key, operation).Scan(&result)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("scan idempotency key: %w", err)
	}
	return result, nil
}

const deleteOldIdempotencyKeysQuery = `
DELETE FROM idempotency WHERE created_at < NOW() - INTERVAL '1 day'
`

func (r Idempotency) DeleteOldKeys(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, deleteOldIdempotencyKeysQuery)
	if err != nil {
		return fmt.Errorf("delete old idempotency keys: %w", err)
	}
	return nil
}
