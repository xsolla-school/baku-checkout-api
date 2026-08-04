package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetIdempotentOrder(ctx context.Context, userID int, key string) (*models.Order, bool, error) {
	keyQuery := `
		SELECT order_id
		FROM idempotency_keys
		WHERE user_id = $1
		  AND key = $2
		  AND created_at > NOW() - make_interval(secs => $3)
	`

	var orderID *int
	err := s.pool.QueryRow(ctx, keyQuery, userID, key, idempotencyTTL.Seconds()).Scan(&orderID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("%w: failed to load idempotency key", err)
	}

	if orderID == nil {
		return nil, true, nil
	}

	orderQuery := `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	err = s.pool.QueryRow(ctx, orderQuery, *orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalPrice,
		&order.Status,
		&order.CreatedAt)

	if err != nil {
		return nil, false, fmt.Errorf("%w: failed to load idempotent order", err)
	}

	return &order, true, nil
}

func (s *Store) SaveIdempotentOrder(ctx context.Context, userID int, key string, order *models.Order) error {
	query := `
		INSERT INTO idempotency_keys (user_id, key, order_id, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, key) DO NOTHING
	`

	var orderID *int
	status := "failed"
	if order != nil {
		orderID = &order.ID
		status = "succeeded"
	}

	if _, err := s.pool.Exec(ctx, query, userID, key, orderID, status); err != nil {
		return fmt.Errorf("%w: failed to save idempotency key", err)
	}

	return nil
}
