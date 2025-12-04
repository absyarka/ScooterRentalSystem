package handlers

import "context"

type IdempotencyHandler interface {
	HandleBegin(ctx context.Context, key string, operation string) (string, error)
	HandleEnd(ctx context.Context, key string, operation string, result string) error
}
