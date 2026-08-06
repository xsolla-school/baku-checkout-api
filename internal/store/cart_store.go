package store

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

func (s *Store) CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error) {

	if _, err := s.GetUserCart(ctx, userID); err == nil {
		return nil, fmt.Errorf("user cart %d already exists", userID)
	}

	for _, item := range cartItems {
		itm, err := s.GetItemByID(ctx, item.ItemID)
		if err != nil {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}

		if itm.Stock < item.Quantity {
			return nil, fmt.Errorf("item %d has insufficient stock", item.ItemID)
		}
	}

	cart := &models.Cart{
		UserID:         userID,
		CartItems:      cartItems,
		LastActivityAt: time.Now(),
	}

	query := `
			INSERT INTO carts (user_id, last_activity_at)
			VALUES ($1, $2)
			RETURNING id
		`

	if err := s.conn.QueryRow(
		ctx,
		query,
		cart.UserID,
		cart.LastActivityAt,
	).Scan(&cart.ID); err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}

	query = `
			INSERT INTO cart_items (cart_id, item_id, quantity)
			VALUES ($1, $2, $3)
		`

	for _, item := range cart.CartItems {
		_, err := s.conn.Exec(
			ctx,
			query,
			cart.ID,
			item.ItemID,
			item.Quantity,
		)

		if err != nil {
			return nil, fmt.Errorf("insert cart item: %w", err)
		}
	}

	return cart, nil
}

func (s *Store) UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error) {

	cart, err := s.GetUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	if quantity <= 0 {
		deleteQuery := `DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`
		_, err := s.conn.Exec(ctx, deleteQuery, cart.ID, itemID)
		if err != nil {
			return nil, fmt.Errorf("delete cart item: %w", err)
		}
	} else {

		upsertQuery := `
	          INSERT INTO cart_items (cart_id, item_id, quantity)
	          VALUES ($1, $2, $3)
	          ON CONFLICT (cart_id, item_id)
	          DO UPDATE SET quantity = EXCLUDED.quantity
	      `
		_, err := s.conn.Exec(ctx, upsertQuery, cart.ID, itemID, quantity)
		if err != nil {
			return nil, fmt.Errorf("upsert cart item: %w", err)
		}
	}

	return s.GetCartItems(ctx, cart.ID)
}

func (s *Store) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {

	query := "SELECT id, user_id, total, status, created_at FROM orders WHERE id = $1"

	row := s.conn.QueryRow(ctx, query, id)

	var order models.Order

	err := row.Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.TotalPrice,
		&order.Items)

	if err != nil {
		return nil, fmt.Errorf("scan order by id: %w", err)
	}

	return &order, nil
}

func (s *Store) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {

	query := "SELECT id, user_id, last_activity_at FROM carts WHERE user_id = $1"

	row := s.conn.QueryRow(ctx, query, userID)

	cart := &models.Cart{}

	if err := row.Scan(
		&cart.ID,
		&cart.UserID,
		&cart.LastActivityAt,
	); err != nil {
		return nil, err
	}

	cartItems, err := s.GetCartItems(ctx, cart.ID)

	if err != nil {
		return nil, err
	}

	cart.CartItems = cartItems

	return cart, nil
}

func (s *Store) GetCartItems(ctx context.Context, cartID int) ([]models.CartItem, error) {
	query := `
		SELECT item_id, quantity
		FROM cart_items
		WHERE cart_id = $1
	`

	rows, err := s.conn.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("query cart items: %w", err)
	}
	defer rows.Close()

	var items []models.CartItem

	for rows.Next() {
		var item models.CartItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Quantity,
		); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (s *Store) DeleteCart(ctx context.Context, userID int) error {

	query := "DELETE FROM carts WHERE user_id = $1"

	if _, err := s.conn.Exec(ctx, query, userID); err != nil {
		return fmt.Errorf("delete user cart: %w", err)
	}

	return nil
}
