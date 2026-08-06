package store

import (
	"checkout-api/models"
	"fmt"
	"time"
)

func (store *Store) PlaceUserOrder(userID int) (*models.Order, int, error) {
	tx, err := store.db.Begin()
	if err != nil {
		return nil, 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
       SELECT ci.item_id, ci.quantity, i.price, i.stock_size 
       FROM cart_items ci
       JOIN items i ON ci.item_id = i.id
       WHERE ci.user_id = $1`, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch cart items: %v", err)
	}

	type cartRow struct {
		itemID    int
		quantity  int
		price     int
		stockSize int
	}

	var cartItems []cartRow
	for rows.Next() {
		var item cartRow
		if err := rows.Scan(&item.itemID, &item.quantity, &item.price, &item.stockSize); err != nil {
			rows.Close()
			return nil, 500, fmt.Errorf("failed to scan cart row: %v", err)
		}
		cartItems = append(cartItems, item)
	}
	rows.Close()

	if len(cartItems) == 0 {
		return nil, 400, fmt.Errorf("cart is empty")
	}

	totalPrice := 0
	for _, item := range cartItems {
		if item.stockSize < item.quantity {
			return nil, 400, fmt.Errorf("insufficient stock for item ID %d", item.itemID)
		}
		totalPrice += item.price * item.quantity
	}

	var orderID int
	err = tx.QueryRow(`
       INSERT INTO orders (user_id, total_price, status)
       VALUES ($1, $2, $3)
       RETURNING id`, userID, totalPrice, "completed").Scan(&orderID)

	if err != nil {
		return nil, 500, fmt.Errorf("failed to insert order: %v", err)
	}

	orderItems := make([]models.LineItem, 0, len(cartItems))
	for _, item := range cartItems {
		_, err = tx.Exec(`
          INSERT INTO order_items (order_id, item_id, quantity, price)
          VALUES ($1, $2, $3, $4)`, orderID, item.itemID, item.quantity, item.price)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to insert order item: %v", err)
		}

		_, err = tx.Exec(`
          UPDATE items 
          SET stock_size = stock_size - $1 
          WHERE id = $2`, item.quantity, item.itemID)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to update stock: %v", err)
		}

		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.itemID,
			Quantity: item.quantity,
			Price:    item.price,
		})
	}

	if _, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID); err != nil {
		return nil, 500, fmt.Errorf("failed to clear cart_items: %v", err)
	}
	if _, err = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return nil, 500, fmt.Errorf("failed to clear carts: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &models.Order{
		ID:         orderID,
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "completed",
		CreatedAt:  time.Now(),
		Items:      orderItems,
	}, 201, nil
}

func (store *Store) GetUserOrders(userID int) ([]*models.Order, int, error) {
	query := `
       SELECT 
          o.id, 
          o.user_id, 
          o.total_price, 
          o.status, 
          COALESCE(oi.item_id, 0), 
          COALESCE(oi.quantity, 0), 
          COALESCE(oi.price, 0)
       FROM orders o
       LEFT JOIN order_items oi ON o.id = oi.order_id
       WHERE o.user_id = $1
       ORDER BY o.id DESC`

	rows, err := store.db.Query(query, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch user orders: %v", err)
	}
	defer rows.Close()

	orderMap := make(map[int]*models.Order)
	orderIDs := make([]int, 0)

	for rows.Next() {
		var orderID, uID, totalPrice, itemID, quantity, price int
		var status string

		err := rows.Scan(&orderID, &uID, &totalPrice, &status, &itemID, &quantity, &price)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to scan order row: %v", err)
		}

		order, exists := orderMap[orderID]
		if !exists {
			order = &models.Order{
				ID:         orderID,
				UserID:     uID,
				TotalPrice: totalPrice,
				Status:     status,
				CreatedAt:  time.Now(),
				Items:      make([]models.LineItem, 0),
			}
			orderMap[orderID] = order
			orderIDs = append(orderIDs, orderID)
		}

		if itemID > 0 {
			order.Items = append(order.Items, models.LineItem{
				ItemID:   itemID,
				Quantity: quantity,
				Price:    price,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, 500, fmt.Errorf("error reading order rows: %v", err)
	}

	orders := make([]*models.Order, 0, len(orderIDs))
	for _, id := range orderIDs {
		orders = append(orders, orderMap[id])
	}

	return orders, 200, nil
}
