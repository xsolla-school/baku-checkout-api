package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) CreateCart(ctx context.Context, cart *models.Cart) (*models.Cart, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to begin transaction", err)
	}
	defer tx.Rollback(ctx)

	cartQuery := `
		INSERT INTO carts (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE
		SET last_activity = NOW()
		WHERE carts.last_activity <= NOW() - make_interval(secs => $2)
		RETURNING id, last_activity
	`

	err = tx.QueryRow(ctx, cartQuery, cart.UserID, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart already exists")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create cart", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cart.ID); err != nil {
		return nil, fmt.Errorf("%w: failed to clear cart", err)
	}

	lineQuery := `
		INSERT INTO cart_items (cart_id, item_id, price, quantity)
		SELECT $1, id, price, $3
		FROM items
		WHERE id = $2
		RETURNING price
	`

	for i := range cart.Items {
		err := tx.QueryRow(ctx, lineQuery, cart.ID, cart.Items[i].ItemID, cart.Items[i].Quantity).
			Scan(&cart.Items[i].Price)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("item %d not found", cart.Items[i].ItemID)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: failed to add item %d to cart", err, cart.Items[i].ItemID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%w: failed to commit cart", err)
	}

	return cart, nil
}

func (s *Store) GetCart(ctx context.Context, userID int) (*models.Cart, error) {
	query := `
		UPDATE carts
		SET last_activity = NOW()
		WHERE user_id = $1
		  AND last_activity > NOW() - make_interval(secs => $2)
		RETURNING id, user_id, last_activity
	`

	var cart models.Cart
	err := s.pool.QueryRow(ctx, query, userID, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.UserID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to load cart", err)
	}

	cart.Items, err = s.cartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	return &cart, nil
}

func (s *Store) UpdateCartItem(ctx context.Context, userID, itemID, quantity int) (*models.Cart, error) {
	query := `
		WITH active_cart AS (
			UPDATE carts
			SET last_activity = NOW()
			WHERE user_id = $1
			  AND last_activity > NOW() - make_interval(secs => $4)
			RETURNING id, user_id, last_activity
		)
		UPDATE cart_items ci
		SET quantity = $3
		FROM active_cart ac
		WHERE ci.cart_id = ac.id
		  AND ci.item_id = $2
		RETURNING ac.id, ac.user_id, ac.last_activity
	`

	var cart models.Cart
	err := s.pool.QueryRow(ctx, query, userID, itemID, quantity, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.UserID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart or item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to update cart item", err)
	}

	cart.Items, err = s.cartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	return &cart, nil
}

func (s *Store) DeleteCartItem(ctx context.Context, userID, itemID int) error {
	query := `
		WITH active AS (
			UPDATE carts
			SET last_activity = NOW()
			WHERE user_id = $1
			  AND last_activity > NOW() - make_interval(secs => $3)
			RETURNING id
		)
		DELETE FROM cart_items ci
		USING active a
		WHERE ci.cart_id = a.id
		  AND ci.item_id = $2
		RETURNING ci.cart_id
	`

	var cartID int
	err := s.pool.QueryRow(ctx, query, userID, itemID, cartTTL.Seconds()).Scan(&cartID)

	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("cart or item not found")
	}
	if err != nil {
		return fmt.Errorf("%w: failed to delete cart item", err)
	}

	emptyQuery := `
		DELETE FROM carts c
		WHERE c.id = $1
		  AND NOT EXISTS (SELECT 1 FROM cart_items ci WHERE ci.cart_id = c.id)
	`

	if _, err := s.pool.Exec(ctx, emptyQuery, cartID); err != nil {
		return fmt.Errorf("%w: failed to delete empty cart", err)
	}

	return nil
}

func (s *Store) DeleteCart(ctx context.Context, userID int) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("%w: failed to delete cart", err)
	}

	return nil
}

func (s *Store) cartItems(ctx context.Context, cartID int) ([]models.LineItem, error) {
	query := `
		SELECT item_id, price, quantity
		FROM cart_items
		WHERE cart_id = $1
	`

	rows, err := s.pool.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on cart items", err)
	}
	defer rows.Close()

	items := make([]models.LineItem, 0)
	for rows.Next() {
		var lineItem models.LineItem
		err := rows.Scan(
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan cart item row", err)
		}
		items = append(items, lineItem)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read cart item rows", rows.Err())
	}

	return items, nil
}
