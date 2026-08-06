package service

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

type UserStore interface {
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
}

func (s *Service) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {

	user, err := s.store.GetUserByEmail(ctx, email)

	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}

	return user, nil
}

func (s *Service) CreateUser(ctx context.Context, user *models.User) error {

	err := s.store.CreateUser(ctx, user)

	if err != nil {
		return fmt.Errorf("create user: %w", err)
	}

	return nil
}
