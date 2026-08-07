package store

import (
	"context"
	"fmt"

	"checkout-api/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	_, err := s.conn.Exec(
		ctx,
		`insert into refresh_tokens (token, user_id, expires_at, is_active)
		values ($1, $2, $3, $4)`,
		token.Token,
		token.UserID,
		token.ExpiresAt,
		token.IsActive,
	)
	if err != nil {
		return fmt.Errorf("failed to save refresh token: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	row := s.conn.QueryRow(
		ctx,
		`select token, user_id, expires_at, is_active
		from refresh_tokens
		where token = $1`,
		token,
	)

	var refreshToken models.RefreshToken
	err := row.Scan(&refreshToken.Token, &refreshToken.UserID, &refreshToken.ExpiresAt, &refreshToken.IsActive)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get refresh token: %w", err)
	}

	return &refreshToken, nil
}

func (s *PostgresStore) DeactivateRefreshToken(ctx context.Context, token string) error {
	_, err := s.conn.Exec(
		ctx,
		"update refresh_tokens set is_active = false where token = $1",
		token,
	)
	if err != nil {
		return fmt.Errorf("failed to deactivate refresh token: %w", err)
	}

	return nil
}
