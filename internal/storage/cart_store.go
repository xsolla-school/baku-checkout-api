package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		fmt.Printf("failed to begin cart transaction: %v\n", err)
		return
	}
	defer tx.Rollback(ctx)

	q := Query{DBTX: tx}

	// insert the main cart record
	_, err = q.InsertCart(ctx, cart.ID, cart.UserID, time.Now())
	if err != nil {
		fmt.Printf("failed to insert cart: %v\n", err)
		return
	}

	// insert all items into cart_items
	for _, item := range cart.Items {
		_, err = q.InsertCartItem(ctx, cart.ID, item.ItemID, item.Quantity)
		if err != nil {
			fmt.Printf("failed to insert cart item: %v\n", err)
			return
		}
	}
	tx.Commit(ctx)
}

// GetUserCart retrieves the cart and checks for TTL expiration
func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) *models.Cart {
	cart := &models.Cart{UserID: userID}

	q := Query{DBTX: s.pool}

	// fetch the cart for the specific user
	err := q.GetCartMetadataByUserID(ctx, userID).Scan(&cart.ID, &cart.UpdatedAt)
	if err != nil {
		return nil // cart doesn't exist
	}

	if time.Since(cart.UpdatedAt) > 30*time.Minute {
		s.DeleteCart(ctx, userID)
		return nil
	}

	q.UpdateCartTTL(ctx, cart.ID)

	// Join with the items table so we get the current price as well
	rows, err := q.GetCartItemsWithPrices(ctx, cart.ID)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item models.LineItem
			if rows.Scan(&item.ItemID, &item.Quantity, &item.Price) == nil {
				cart.Items = append(cart.Items, item)
			}
		}
	}

	return cart

}

// DeleteCart wipes the cart out completely (CASCADE handles the items)
func (s *PostgresStore) DeleteCart(ctx context.Context, userID int) {
	q := Query{DBTX: s.pool}
	q.DeleteCartByUserID(ctx, userID)
}

// UpdateCartItemQuantity updates the quantity and refreshes the cart TTL
func (s *PostgresStore) UpdateCartItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	var cartID string
	q := Query{DBTX: s.pool}

	err := q.GetCartIDByUserID(ctx, userID).Scan(&cartID)
	if err != nil {
		return nil, fmt.Errorf("cart not found")
	}

	res, err := q.UpdateCartItemQty(ctx, quantity, cartID, itemID)
	if err != nil || res.RowsAffected() == 0 {
		return nil, fmt.Errorf("item not found in cart")
	}

	q.UpdateCartTTL(ctx, cartID)

	return s.GetUserCart(ctx, userID), nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	var cartID string
	q := Query{DBTX: s.pool}

	err := q.GetCartIDByUserID(ctx, userID).Scan(&cartID)
	if err != nil {
		return false, fmt.Errorf("cart not found")
	}

	res, err := q.DeleteCartItem(ctx, cartID, itemID)
	if err != nil || res.RowsAffected() == 0 {
		return false, fmt.Errorf("item not found in cart")
	}

	// check if the cart is completely empty now
	var count int
	err = q.CountCartItems(ctx, cartID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to count cart items")
	}

	if count == 0 {
		s.DeleteCart(ctx, userID)
		return true, nil // True means the cart was deleted
	}

	// Otherwise, just refresh the TTL
	q.UpdateCartTTL(ctx, cartID)

	return false, nil
}
