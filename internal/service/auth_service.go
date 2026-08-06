package service

import (
	"checkout-api/internal/models"
	"context"
	"time"
)

type AuthStore interface {
	SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, tokenHash string) error
}

type AuthService struct {
	store AuthStore
}
