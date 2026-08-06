package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) CreateOrder(ctx context.Context, userID int, items []models.LineItem, totalPrice int, status string) (*models.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to begin transaction", err)
	}
	defer tx.Rollback(ctx)

	q := NewQuery(tx)

	order := models.Order{
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     status,
	}

	err = q.InsertOrder(ctx, userID, totalPrice, status).
		Scan(&order.ID,
			&order.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("%w: failed to insert order", err)
	}

	order.Items = make([]models.LineItem, 0, len(items))
	for _, item := range items {
		var stock, price int
		err := q.GetItemForUpdate(ctx, item.ItemID).Scan(&stock, &price)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: failed to lock item %d", err, item.ItemID)
		}

		if stock < item.Quantity {
			return nil, fmt.Errorf("item %d has only %d left", item.ItemID, stock)
		}

		if _, err := q.DecrementItemStock(ctx, item.ItemID, item.Quantity); err != nil {
			return nil, fmt.Errorf("%w: failed to update stock for item %d", err, item.ItemID)
		}

		var lineItem models.LineItem
		err = q.InsertOrderItem(ctx, order.ID, item.ItemID, price, item.Quantity).
			Scan(&lineItem.ItemID,
				&lineItem.Price,
				&lineItem.Quantity)

		if err != nil {
			return nil, fmt.Errorf("%w: failed to insert order item %d", err, item.ItemID)
		}

		order.Items = append(order.Items, lineItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%w: failed to commit order", err)
	}

	return &order, nil
}

func (s *Store) GetOrderHistory(ctx context.Context, userID int) ([]*models.Order, error) {
	rows, err := s.query.GetOrdersByUserID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetOrderHistory", err)
	}
	defer rows.Close()

	orders := make([]*models.Order, 0)
	ordersByID := make(map[int]*models.Order)
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan order row", err)
		}
		order.Items = make([]models.LineItem, 0)
		orders = append(orders, &order)
		ordersByID[order.ID] = &order
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read order rows", rows.Err())
	}

	if len(orders) == 0 {
		return orders, nil
	}

	orderIDs := make([]int, 0, len(orders))
	for _, order := range orders {
		orderIDs = append(orderIDs, order.ID)
	}

	lineRows, err := s.query.GetOrderItemsByOrderIDs(ctx, orderIDs)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on order items", err)
	}
	defer lineRows.Close()

	for lineRows.Next() {
		var orderID int
		var lineItem models.LineItem
		err := lineRows.Scan(
			&orderID,
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan order item row", err)
		}
		if order, ok := ordersByID[orderID]; ok {
			order.Items = append(order.Items, lineItem)
		}
	}
	if lineRows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read order item rows", lineRows.Err())
	}

	return orders, nil
}
