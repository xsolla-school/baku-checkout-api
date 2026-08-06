package store

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error) {

	query := "SELECT id, user_id, total, status, created_at FROM orders where user_id = $1"

	rows, err := s.conn.Query(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("query user orders: %w", err)
	}

	defer rows.Close()

	var orders []*models.Order

	for rows.Next() {
		var order models.Order

		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan order by id: %w", err)
		}

		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan user orders: %w", err)
	}

	for _, order := range orders {

		lineItems, err := s.getOrderItems(ctx, order.ID)

		if err != nil {
			return nil, fmt.Errorf("get order items: %w", err)
		}

		order.Items = lineItems
	}

	return orders, nil
}

func (s *Store) getOrderItems(ctx context.Context, orderID int) ([]models.LineItem, error) {

	query := "SELECT item_id, price, quantity from order_items where order_id = $1"

	rows, err := s.conn.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	var lineItems []models.LineItem

	for rows.Next() {

		var lineItem models.LineItem

		if err := rows.Scan(
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity); err != nil {
			return nil, fmt.Errorf("scan line item: %w", err)
		}

		lineItems = append(lineItems, lineItem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan line items: %w", err)
	}
	return lineItems, nil
}

func (s *Store) CancelOrder(ctx context.Context, orderId int) error {

	query := "UPDATE orders SET status = 'cancelled' WHERE id = $1"

	orderItems, err := s.getOrderItems(ctx, orderId)

	if err != nil {
		return fmt.Errorf("get order by id: %w", err)
	}

	_, err = s.conn.Exec(ctx, query, orderId)

	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	for _, orderItem := range orderItems {

		itm, err := s.GetItemByID(ctx, orderItem.ItemID)

		if err != nil {
			return fmt.Errorf("get item by id: %w", err)
		}

		err = s.UpdateStock(ctx, orderItem.ItemID, orderItem.Quantity+itm.Stock)

		if err != nil {
			return fmt.Errorf("update item: %w", err)
		}
	}

	return nil
}

func (s *Store) CreateOrderTx(ctx context.Context, order *models.Order) error {

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rolling back transaction: %v", err)
		}
	}()

	insertOrderQuery := "INSERT INTO ORDERS (user_id, total, status, created_at) VALUES ($1, $2, $3, $4) RETURNING id"
	insertOrderItemQuery := "INSERT INTO ORDER_ITEMS (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)"

	updateStockQuery := "UPDATE items SET stock = stock - $1 WHERE id = $2 AND stock >= $1"

	err = tx.QueryRow(
		ctx,
		insertOrderQuery,
		order.UserID,
		order.TotalPrice,
		order.Status,
		time.Now()).Scan(&order.ID)

	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, orderItem := range order.Items {

		_, err := tx.Exec(
			ctx,
			insertOrderItemQuery,
			order.ID,
			orderItem.ItemID,
			orderItem.Price,
			orderItem.Quantity)

		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}

		cmdTag, err := tx.Exec(ctx, updateStockQuery, orderItem.Quantity, orderItem.ItemID)
		if err != nil {
			return fmt.Errorf("update stock error: %w", err)
		}

		if cmdTag.RowsAffected() == 0 {
			return fmt.Errorf("insufficient stock for item_id: %d", orderItem.ItemID)
		}
	}

	return tx.Commit(ctx)
}
