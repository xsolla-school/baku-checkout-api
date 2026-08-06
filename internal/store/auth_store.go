package store

import (
	"checkout-api/internal/models"
	"context"
	"time"
)

func (s *Store) SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {
	//TODO implement me
	panic("implement me")
}

func (s *Store) GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {
	//TODO implement me
	panic("implement me")
}

func (s *Store) RevokeRefreshToken(ctx context.Context, tokenHash string) error {
	//TODO implement me
	panic("implement me")
}
