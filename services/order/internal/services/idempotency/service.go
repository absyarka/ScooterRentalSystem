package idempotency

import (
	"context"
	"fmt"
)

type Repository interface {
	Get(ctx context.Context, key string, operation string) (*string, error)
	Save(ctx context.Context, key string, operation string, result string) error
}

type Service struct {
	repository Repository
}

func NewService(repository Repository) Service {
	return Service{
		repository: repository,
	}
}

func (s Service) HandleBegin(ctx context.Context, key string, operation string) (string, error) {
	result, err := s.repository.Get(ctx, key, operation)
	if err != nil {
		return "", fmt.Errorf("get idempotency key: %w", err)
	}
	if result != nil {
		return *result, nil
	}
	return "", nil
}

func (s Service) HandleEnd(ctx context.Context, key string, operation string, result string) error {
	err := s.repository.Save(ctx, key, operation, result)
	if err != nil {
		return fmt.Errorf("save idempotency key: %w", err)
	}
	return nil
}
