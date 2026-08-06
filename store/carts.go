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

	q := NewQuery(tx)

	err = q.UpsertCart(ctx, cart.UserID, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart already exists")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create cart", err)
	}

	if _, err := q.ClearCartItems(ctx, cart.ID); err != nil {
		return nil, fmt.Errorf("%w: failed to clear cart", err)
	}

	for i := range cart.Items {
		err := q.InsertCartItem(ctx, cart.ID, cart.Items[i].ItemID, cart.Items[i].Quantity).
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
	var cart models.Cart
	err := s.query.TouchCart(ctx, userID, cartTTL.Seconds()).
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
	var cart models.Cart
	err := s.query.UpdateCartItemQuantity(ctx, userID, itemID, quantity, cartTTL.Seconds()).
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
	var cartID int
	err := s.query.DeleteCartItem(ctx, userID, itemID, cartTTL.Seconds()).Scan(&cartID)

	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("cart or item not found")
	}
	if err != nil {
		return fmt.Errorf("%w: failed to delete cart item", err)
	}

	if _, err := s.query.DeleteCartIfEmpty(ctx, cartID); err != nil {
		return fmt.Errorf("%w: failed to delete empty cart", err)
	}

	return nil
}

func (s *Store) DeleteCart(ctx context.Context, userID int) error {
	if _, err := s.query.DeleteCartByUserID(ctx, userID); err != nil {
		return fmt.Errorf("%w: failed to delete cart", err)
	}

	return nil
}

func (s *Store) cartItems(ctx context.Context, cartID int) ([]models.LineItem, error) {
	rows, err := s.query.GetCartItems(ctx, cartID)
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
