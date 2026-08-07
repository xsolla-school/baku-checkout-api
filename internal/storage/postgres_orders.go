package store

import (
	"context"
	"fmt"

	"checkout-api/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if status == "paid" {
		for _, item := range items {
			var stock int
			err = tx.QueryRow(
				ctx,
				"select stock from items where id = $1 for update",
				item.ItemID,
			).Scan(&stock)
			if err != nil {
				if err == pgx.ErrNoRows {
					return nil, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
				}
				return nil, fmt.Errorf("failed to lock item stock: %w", err)
			}
			if stock < item.Quantity {
				return nil, fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID)
			}
		}
	}

	var orderID int
	err = tx.QueryRow(
		ctx,
		"insert into orders (user_id, total, status) values ($1, $2, $3) returning id",
		userID,
		total,
		status,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range items {
		_, err = tx.Exec(
			ctx,
			"insert into order_items (order_id, item_id, price, quantity) values ($1, $2, $3, $4)",
			orderID,
			item.ItemID,
			item.Price,
			item.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if status == "paid" {
		for _, item := range items {
			_, err := tx.Exec(
				ctx,
				"update items set stock = stock - $1 where id = $2",
				item.Quantity,
				item.ItemID,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to update item stock: %w", err)
			}
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	order := &models.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	return order, nil
}

func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	row := s.conn.QueryRow(
		ctx,
		"select response_body, status_code, expires_at from idempotency_keys where idempotency_key = $1",
		key,
	)

	var record models.IdempotencyRecord
	err := row.Scan(&record.Response, &record.StatusCode, &record.Expiry)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get idempotency record: %w", err)
	}

	return &record, nil
}

func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	_, err := s.conn.Exec(
		ctx,
		`insert into idempotency_keys (idempotency_key, response_body, status_code, expires_at)
		values ($1, $2, $3, $4)
		on conflict (idempotency_key)
		do update set
			response_body = excluded.response_body,
			status_code = excluded.status_code,
			expires_at = excluded.expires_at`,
		key,
		record.Response,
		record.StatusCode,
		record.Expiry,
	)
	if err != nil {
		return fmt.Errorf("failed to save idempotency record: %w", err)
	}

	return nil
}
