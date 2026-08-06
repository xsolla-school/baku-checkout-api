package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) CreateUser(ctx context.Context, email string, hash []byte) (*models.User, error) {
	var user models.User
	err := s.query.InsertUser(ctx, email, hash).Scan(
		&user.ID,
		&user.Email)

	if err != nil {
		return nil, fmt.Errorf("%w: failed to insert user", err)
	}

	return &user, nil
}

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := s.query.GetUserByEmail(ctx, email).Scan(
		&user.ID,
		&user.Email,
		&user.Hash)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("user not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to scan user row", err)
	}

	return &user, nil
}
