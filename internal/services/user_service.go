package services

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"checkout-api/internal/models"
	storage "checkout-api/internal/storage"
	"golang.org/x/crypto/bcrypt"
)

type UserStore interface {
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	CreateUser(ctx context.Context, username string, password string) (*models.User, error)
}

type UserService struct {
	store UserStore
}

func NewUserService(store UserStore) *UserService {
	return &UserService{store: store}
}

func (s *UserService) SignUp(ctx context.Context, username string, password string) (*models.User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, ErrUsernameRequired
	}
	if password == "" {
		return nil, ErrPasswordRequired
	}

	existingUser, err := s.store.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, storage.ErrUserNotFound) {
			// user does not exist yet, continue
		} else {
			return nil, fmt.Errorf("get user by username: %w", err)
		}
	}
	if existingUser != nil {
		return nil, fmt.Errorf("sign up: %w", ErrUsernameTaken)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user, err := s.store.CreateUser(ctx, username, string(hash))
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}
