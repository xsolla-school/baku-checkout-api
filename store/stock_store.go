package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrOutOfStockk = errors.New("item is out of stock")

func purchaseItem(ctx context.Context, pool *pgxpool.Pool, itemID int, quantity int) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var stock int

	err = tx.QueryRow(
		ctx,
		`SELECT stock
		 FROM items
		 WHERE id = $1
		 FOR UPDATE`,
		itemID,
	).Scan(&stock)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("item not found")
	}
	if err != nil {
		return fmt.Errorf("get item stock: %w", err)
	}

	if stock < quantity {
		return ErrOutOfStockk
	}

	_, err = tx.Exec(
		ctx,
		`UPDATE items
		 SET stock = stock - $1
		 WHERE id = $2`,
		quantity,
		itemID,
	)
	if err != nil {
		return fmt.Errorf("update item stock: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit purchase: %w", err)
	}

	return nil
}
