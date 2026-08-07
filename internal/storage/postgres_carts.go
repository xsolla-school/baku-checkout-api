package store

import (
	"context"
	"fmt"

	"checkout-api/internal/models"

	"github.com/jackc/pgx/v5"
)

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "insert into carts (id, user_id) values ($1, $2)", cart.ID, cart.UserID)
	if err != nil {
		return fmt.Errorf("failed to insert cart: %w", err)
	}

	for _, item := range cart.Items {
		_, err = tx.Exec(
			ctx,
			"insert into cart_items (cart_id, item_id, price, quantity) values ($1, $2, $3, $4)",
			cart.ID,
			item.ItemID,
			item.Price,
			item.Quantity,
		)
		if err != nil {
			return fmt.Errorf("failed to insert cart item: %w", err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart models.Cart

	err := s.conn.QueryRow(ctx, "select id, user_id from carts where user_id = $1", userID).
		Scan(&cart.ID, &cart.UserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCartNotFound
		}
		return nil, fmt.Errorf("%w: failed to run query on GetUserCart", err)
	}

	rows, err := s.conn.Query(ctx, "select item_id, quantity, price from cart_items where cart_id = $1", cart.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetUserCart items", err)
	}
	defer rows.Close()

	var items []models.LineItem
	for rows.Next() {
		var item models.LineItem
		err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price)
		if err != nil {
			return nil, fmt.Errorf("unable to scan cart item row: %w", err)
		}
		items = append(items, item)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	cart.Items = items

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.conn.Exec(ctx, "delete from carts where user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete cart: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	result, err := s.conn.Exec(ctx, `UPDATE cart_items SET quantity = $1 
            WHERE cart_id = (
			SELECT id
			FROM carts
			WHERE user_id = $2
		) AND item_id = $3
	`, quantity, userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to update cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, ErrCartItemNotFound
	}

	return true, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	result, err := s.conn.Exec(ctx, `
		DELETE FROM cart_items
		WHERE cart_id = (
			SELECT id
			FROM carts
			WHERE user_id = $1
		) AND item_id = $2
	`, userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to remove cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, ErrCartItemNotFound
	}

	return true, nil
}
