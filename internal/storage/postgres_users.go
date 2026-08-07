package store

import (
	"context"
	"fmt"

	"checkout-api/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	row := s.conn.QueryRow(ctx, "select id, email, password, created_at from users where email = $1", email)

	var user models.User
	err := row.Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by email: %w", err)
	}

	return &user, nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, email string, password string) (*models.User, error) {
	row := s.conn.QueryRow(
		ctx,
		"insert into users (email, password) values ($1, $2) returning id, email, password, created_at",
		email,
		password,
	)

	var user models.User
	err := row.Scan(&user.ID, &user.Email, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}
