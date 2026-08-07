package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var cartID int
	err = tx.QueryRow(ctx, "INSERT INTO carts (user_id) VALUES ($1) RETURNING id", cart.UserID).Scan(&cartID)
	if err != nil {
		return fmt.Errorf("failed to create cart: %w", err)
	}

	for _, item := range cart.Items {
		_, err = tx.Exec(ctx, "INSERT INTO cart_items (cart_id, item_id, quantity, price) VALUES ($1, $2, $3, $4)",
			cartID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			return fmt.Errorf("failed to insert cart item: %w", err)
		}
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cartID int
	err := s.conn.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart: %w", err)
	}

	rows, err := s.conn.Query(ctx, "SELECT item_id, quantity, price FROM cart_items ci JOIN items i ON ci.item_id = i.id WHERE cart_id = $1", cartID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items: %w", err)
	}
	defer rows.Close()

	var items []models.LineItem
	for rows.Next() {
		var item models.LineItem
		if err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price); err != nil {
			return nil, fmt.Errorf("failed to scan cart item: %w", err)
		}
		items = append(items, item)
	}

	return &models.Cart{
		ID:     fmt.Sprintf("%d", cartID),
		UserID: userID,
		Items:  items,
	}, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.conn.Exec(ctx, "DELETE FROM carts WHERE user_id = $1", userID)
	return err
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	var cartID int
	err := s.conn.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		return false, fmt.Errorf("cart not found: %w", err)
	}

	res, err := s.conn.Exec(ctx, "UPDATE cart_items SET quantity = $1 WHERE cart_id = $2 AND item_id = $3",
		quantity, cartID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to update cart item: %w", err)
	}

	return res.RowsAffected() > 0, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	var cartID int
	err := s.conn.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		return false, fmt.Errorf("cart not found: %w", err)
	}

	res, err := s.conn.Exec(ctx, "DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2", cartID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to remove cart item: %w", err)
	}

	return res.RowsAffected() > 0, nil
}

func (s *PostgresStore) AddToCart(ctx context.Context, userID int, item models.LineItem) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var cartID int

	err = tx.QueryRow(
		ctx,
		"SELECT id FROM carts WHERE user_id = $1",
		userID,
	).Scan(&cartID)

	if err != nil {
		err = tx.QueryRow(
			ctx,
			"INSERT INTO carts (user_id) VALUES ($1) RETURNING id",
			userID,
		).Scan(&cartID)

		if err != nil {
			return fmt.Errorf("failed to create cart: %w", err)
		}
	}

	var existingQuantity int

	err = tx.QueryRow(
		ctx,
		`
		SELECT quantity
		FROM cart_items
		WHERE cart_id = $1 AND item_id = $2
		`,
		cartID,
		item.ItemID,
	).Scan(&existingQuantity)

	if err == nil {
		_, err = tx.Exec(
			ctx,
			`
			UPDATE cart_items
			SET quantity = quantity + $1
			WHERE cart_id = $2 AND item_id = $3
			`,
			item.Quantity,
			cartID,
			item.ItemID,
		)

		if err != nil {
			return fmt.Errorf("failed to update cart item: %w", err)
		}

	} else {
		_, err = tx.Exec(
			ctx,
			`
			INSERT INTO cart_items
			(cart_id, item_id, quantity)
			VALUES ($1, $2, $3)
			`,
			cartID,
			item.ItemID,
			item.Quantity,
		)

		if err != nil {
			return fmt.Errorf("failed to add item to cart: %w", err)
		}
	}

	return tx.Commit(ctx)
}
