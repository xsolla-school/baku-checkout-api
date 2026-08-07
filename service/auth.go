package service

import (
	"checkout-api/models"
	"context"
)

type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	AddRefreshToken(ctx context.Context, token string) error
}

type AuthService struct {
	store         UserStore
	signingSecret string
}

func NewAuthService(store UserStore, signingSecret string) *AuthService {
	return &AuthService{
		store:         store,
		signingSecret: signingSecret,
	}
}
