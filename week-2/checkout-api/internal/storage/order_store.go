package storage

import (
	models2 "checkout-api/internal/models"
	"context"
	"fmt"
)

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models2.LineItem, total int, status string) (*models2.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var orderID int
	query := `INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id`
	err = tx.QueryRow(ctx, query, userID, total, status).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	for _, item := range items {
		query = `INSERT INTO order_items (order_id, item_id, quantity, price) VALUES ($1, $2, $3, $4)`
		_, err = tx.Exec(ctx, query, orderID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return &models2.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}, nil
}

func (s *PostgresStore) GetOrderByID(ctx context.Context, id int) (*models2.Order, error) {
	var order models2.Order
	query := `SELECT id, user_id, total, status FROM orders WHERE id = $1`
	err := s.conn.QueryRow(ctx, query, id).Scan(&order.ID, &order.UserID, &order.Total, &order.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	rows, err := s.conn.Query(ctx, "SELECT item_id, quantity, price FROM order_items WHERE order_id = $1", id)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models2.LineItem
		if err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price); err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}

	return &order, nil
}

func (s *PostgresStore) GetOrdersByUserID(ctx context.Context, userID int) ([]*models2.Order, error) {
	query := `SELECT id, user_id, total, status FROM orders WHERE user_id = $1`
	rows, err := s.conn.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []*models2.Order
	for rows.Next() {
		var order models2.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.Total, &order.Status); err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Fetch items for each order (inefficient for large lists, but okay for this scope)
		itemsRows, err := s.conn.Query(ctx, "SELECT item_id, quantity, price FROM order_items WHERE order_id = $1", order.ID)
		if err == nil {
			for itemsRows.Next() {
				var item models2.LineItem
				if err := itemsRows.Scan(&item.ItemID, &item.Quantity, &item.Price); err == nil {
					order.Items = append(order.Items, item)
				}
			}
			itemsRows.Close()
		}

		orders = append(orders, &order)
	}
	return orders, nil
}

func (s *PostgresStore) UpdateOrderStatus(ctx context.Context, id int, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	_, err := s.conn.Exec(ctx, query, status, id)
	if err != nil {
		return fmt.Errorf("failed to update order status: %w", err)
	}
	return nil
}

func (s *PostgresStore) DecrementStock(ctx context.Context, itemID int, quantity int) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var stock int
	// Use SELECT FOR UPDATE to lock the row
	err = tx.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1 FOR UPDATE", itemID).Scan(&stock)
	if err != nil {
		return fmt.Errorf("failed to select item for update: %w", err)
	}

	if stock < quantity {
		return fmt.Errorf("insufficient stock")
	}

	_, err = tx.Exec(ctx, "UPDATE items SET stock = stock - $1 WHERE id = $2", quantity, itemID)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}
