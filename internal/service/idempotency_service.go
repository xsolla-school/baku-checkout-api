package service

import (
	"context"
	"fmt"
)

type IdempotencyStore interface {
	CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error)
	AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error
}

func (s *Service) CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error) {

	statusCode, body, err := s.store.CheckIdempotencyKey(ctx, userID, key)

	if err != nil {
		return 0, nil, fmt.Errorf("check idempotency key: %w", err)
	}

	return statusCode, body, nil
}

func (s *Service) AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error {

	return s.store.AddIdempotencyKey(ctx, userID, key, statusCode, body)
}
