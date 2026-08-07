package store

import (
	"checkout-api/models"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

type PostgresUserStore struct {
	conn *pgx.Conn
}

func NewPostgresUserStore(conn *pgx.Conn) *PostgresUserStore {
	s := &PostgresUserStore{conn: conn}
	return s
}

func (s *PostgresUserStore) CreateUser(ctx context.Context, username string, hash []byte) (*models.User, error) {

	user := &models.User{
		Username: username,
		Password: hash,
	}

	err := s.conn.QueryRow(ctx, "INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id", username, hash).Scan(&user.ID)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}

	return user, nil
}

func (s *PostgresUserStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := s.conn.QueryRow(ctx, "SELECT id, username, password FROM users WHERE username = $1", username).Scan(&user.ID, &user.Username, &user.Password)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("get user by username: %w", err)
	}

	return &user, nil
}

func (s *PostgresUserStore) SaveRefreshToken(ctx context.Context, userID int, refreshToken string, expiresAt time.Time) error {
	tokenHash := sha256.Sum256([]byte(refreshToken))

	_, err := s.conn.Exec(ctx, "INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3)", userID, tokenHash[:], expiresAt)
	if err != nil {
		return fmt.Errorf("save refresh token: %w", err)
	}
	return nil
}

func (s *PostgresUserStore) RotateRefreshToken(ctx context.Context, oldToken string, newToken string, newExpiresAt time.Time) (int, error) {

	oldHash := sha256.Sum256([]byte(oldToken))
	newHash := sha256.Sum256([]byte(newToken))

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}
	defer tx.Rollback(ctx)

	var tokenID int
	var userID int

	err = tx.QueryRow(ctx, "SELECT id, user_id FROM refresh_tokens WHERE token_hash = $1 AND active = TRUE AND expires_at > NOW() FOR UPDATE ", oldHash[:]).Scan(&tokenID, &userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}

	_, err = tx.Exec(ctx, "UPDATE refresh_tokens SET active = FALSE, revoked_at = NOW() WHERE id = $1", tokenID)
	if err != nil {
		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}

	_, err = tx.Exec(ctx, "INSERT INTO refresh_tokens (user_id, token_hash, expires_at) VALUES ($1, $2, $3) ", userID, newHash[:], newExpiresAt)
	if err != nil {
		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, fmt.Errorf("rotate refresh token: %w", err)
	}

	return userID, nil
}
