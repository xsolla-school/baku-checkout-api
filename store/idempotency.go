package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetIdempotentOrder(ctx context.Context, userID int, key string) (*models.Order, bool, error) {
	var orderID *int
	err := s.query.GetIdempotencyKey(ctx, userID, key, idempotencyTTL.Seconds()).Scan(&orderID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("%w: failed to load idempotency key", err)
	}

	if orderID == nil {
		return nil, true, nil
	}

	var order models.Order
	err = s.query.GetOrderByID(ctx, *orderID).Scan(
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
	var orderID *int
	status := "failed"
	if order != nil {
		orderID = &order.ID
		status = "succeeded"
	}

	if _, err := s.query.InsertIdempotencyKey(ctx, userID, key, orderID, status); err != nil {
		return fmt.Errorf("%w: failed to save idempotency key", err)
	}

	return nil
}
