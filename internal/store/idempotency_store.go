package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error) {

	query := "SELECT status_code, body FROM idempotency_records WHERE key = $1 AND user_id = $2"

	var statusCode int
	var body []byte

	err := s.conn.QueryRow(ctx, query, key, userID).Scan(&statusCode, &body)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil, nil
		}
		return 0, nil, fmt.Errorf("check idempotency key: %w", err)
	}

	return statusCode, body, nil
}

func (s *Store) AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error {
	query := `
        INSERT INTO idempotency_records (user_id, key, status_code, body, created_at) 
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (user_id, key) DO NOTHING
    `

	_, err := s.conn.Exec(
		ctx,
		query,
		userID,
		key,
		statusCode,
		body,
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert idempotency record: %w", err)
	}

	return nil
}
