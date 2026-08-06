package store

import (
	"checkout-api/models"
	"database/sql"
	"fmt"
	"net/http"
	"time"
)

func (store *Store) UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error) {
	var itemPrice, stockSize int
	err := store.db.QueryRow(`SELECT price, stock_size FROM items WHERE id = $1`, itemID).Scan(&itemPrice, &stockSize)
	if err == sql.ErrNoRows {
		return nil, 404, fmt.Errorf("item not found")
	} else if err != nil {
		return nil, 500, fmt.Errorf("database error: %v", err)
	}

	if stockSize < quantity {
		return nil, 400, fmt.Errorf("insufficient stock")
	}

	tx, err := store.db.Begin()
	if err != nil {
		return nil, 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	var updatedAt time.Time
	err = tx.QueryRow(`SELECT updated_at FROM carts WHERE user_id = $1`, userID).Scan(&updatedAt)

	if err == nil {
		if time.Since(updatedAt) > 30*time.Minute {
			_, _ = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID)
			_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
		} else {
			_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
		}
	} else if err == sql.ErrNoRows {
		_, err = tx.Exec(`INSERT INTO carts (user_id, updated_at) VALUES ($1, NOW())`, userID)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to create cart: %v", err)
		}
	} else {
		return nil, 500, fmt.Errorf("failed to fetch cart: %v", err)
	}

	if quantity <= 0 {
		_, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2`, userID, itemID)
	} else {
		upsertQuery := `
          INSERT INTO cart_items (user_id, item_id, quantity)
          VALUES ($1, $2, $3)
          ON CONFLICT (user_id, item_id) 
          DO UPDATE SET quantity = EXCLUDED.quantity`
		_, err = tx.Exec(upsertQuery, userID, itemID, quantity)
	}
	if err != nil {
		return nil, 500, fmt.Errorf("failed to update cart item: %v", err)
	}

	rows, err := tx.Query(`
       SELECT ci.item_id, ci.quantity, i.price 
       FROM cart_items ci
       JOIN items i ON ci.item_id = i.id
       WHERE ci.user_id = $1`, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch updated cart: %v", err)
	}
	defer rows.Close()

	cartItems := make([]models.LineItem, 0)
	for rows.Next() {
		var line models.LineItem
		if err := rows.Scan(&line.ItemID, &line.Quantity, &line.Price); err == nil {
			cartItems = append(cartItems, line)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &models.Cart{
		UserID:    userID,
		Items:     cartItems,
		UpdatedAt: time.Now(),
	}, 200, nil
}

func (store *Store) RemoveCartItem(userID int, itemID int) (int, error) {
	tx, err := store.db.Begin()
	if err != nil {
		return 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	var updatedAt time.Time
	err = tx.QueryRow(`SELECT updated_at FROM carts WHERE user_id = $1`, userID).Scan(&updatedAt)
	if err == sql.ErrNoRows {
		return 404, fmt.Errorf("cart not found")
	} else if err != nil {
		return 500, fmt.Errorf("failed to query cart: %v", err)
	}

	if time.Since(updatedAt) > 30*time.Minute {
		_, _ = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID)
		_ = tx.Commit()
		return 404, fmt.Errorf("cart expired due to inactivity")
	}

	res, err := tx.Exec(`DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2`, userID, itemID)
	if err != nil {
		return 500, fmt.Errorf("failed to remove item: %v", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return 404, fmt.Errorf("item not found in cart")
	}

	var remainingCount int
	_ = tx.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE user_id = $1`, userID).Scan(&remainingCount)

	if remainingCount == 0 {
		_, _ = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID)
	} else {
		_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
	}

	if err := tx.Commit(); err != nil {
		return 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return 204, nil
}
func (store *Store) GetUserCart(userID int) (*models.Cart, int, error) {
	query := `
		SELECT c.updated_at, ci.item_id, i.price, ci.quantity
		FROM carts c
		LEFT JOIN cart_items ci ON c.user_id = ci.user_id
		LEFT JOIN items i ON ci.item_id = i.id
		WHERE c.user_id = $1`

	rows, err := store.db.Query(query, userID)
	if err != nil {
		return nil, http.StatusInternalServerError, err
	}
	defer rows.Close()

	cart := &models.Cart{
		UserID:    userID,
		Items:     []models.LineItem{},
		UpdatedAt: time.Now(),
	}

	for rows.Next() {
		var updatedAt time.Time
		var itemID sql.NullInt64
		var price sql.NullInt64
		var quantity sql.NullInt64

		if err := rows.Scan(&updatedAt, &itemID, &price, &quantity); err != nil {
			return nil, http.StatusInternalServerError, err
		}

		cart.UpdatedAt = updatedAt

		if itemID.Valid {
			cart.Items = append(cart.Items, models.LineItem{
				ItemID:   int(itemID.Int64),
				Quantity: int(quantity.Int64),
				Price:    int(price.Int64),
			})
		}
	}

	return cart, http.StatusOK, nil
}
