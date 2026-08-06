package store

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) SaveRefreshToken(ctx context.Context, userID int, tokenHash string, expiresAt time.Time) error {

	query := "INSERT INTO refresh_tokens (user_id, token_hash, expires_at, revoked, created_at) VALUES ($1, $2, $3, $4, $5)"

	_, err := s.conn.Exec(ctx, query, userID, tokenHash, expiresAt, false, time.Now())

	if err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}

	return nil
}

func (s *Store) GetRefreshToken(ctx context.Context, tokenHash string) (*models.RefreshToken, error) {

	query := "SELECT * FROM refresh_tokens WHERE token_hash = $1"

	row := s.conn.QueryRow(ctx, query, tokenHash)

	var token models.RefreshToken
	err := row.Scan(
		&token.ID,
		&token.UserID,
		&token.TokenHash,
		&token.ExpiresAt,
		&token.Revoked,
		&token.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, errors.New("refresh token not found")
		}
		return nil, fmt.Errorf("get refresh token: %w", err)
	}
	return &token, nil
}

func (s *Store) RevokeRefreshToken(ctx context.Context, tokenHash string) error {

	query := "UPDATE refresh_tokens SET revoked = true WHERE token_hash = $1"

	_, err := s.conn.Exec(ctx, query, tokenHash)

	if err != nil {
		return fmt.Errorf("revoke refresh token: %w", err)
	}
	return nil
}
