package store

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

func (s *Store) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {

	query := "SELECT id, email, password_hash FROM users WHERE email = $1"

	var user models.User
	err := s.conn.QueryRow(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Password,
	)

	if err != nil {
		return nil, fmt.Errorf("GetUserByEmail: %w", err)
	}

	return &user, nil
}

func (s *Store) CreateUser(ctx context.Context, user *models.User) error {

	query := "INSERT INTO users (first_name, last_name, email, password_hash, role, created_at) VALUES ($1, $2, $3, $4, $5, $6)"

	_, err := s.conn.Exec(ctx, query, user.FirstName, user.LastName, user.Email, user.Password, "ROLE_USER", time.Now())

	if err != nil {
		return fmt.Errorf("CreateUser: %w", err)
	}

	return nil
}
