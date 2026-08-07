package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"sort"
)

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order {
	// Start the Transaction (BEGIN)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		fmt.Printf("failed to begin transaction: %v\n", err)
		return nil
	}

	// If the function returns early for ANY reason, Postgres undoes everything.
	defer tx.Rollback(ctx)

	q := Query{DBTX: tx}

	// Sort items by ItemID to prevent transaction deadlocks when locking multiple rows
	sort.Slice(items, func(i, j int) bool {
		return items[i].ItemID < items[j].ItemID
	})

	if status == "paid" {
		for _, item := range items {
			var current models.Item // GetItemByIDForUpdate fetches the full row in query.go

			// lock the row
			err := q.GetItemByIDForUpdate(ctx, item.ItemID).Scan(&current.ID, &current.Name, &current.Description, &current.Price, &current.Stock, &current.CreatedAt)
			if err != nil {
				fmt.Printf("failed to select stock for item %d: %v\n", item.ItemID, err)
				return nil
			}

			if current.Stock < item.Quantity {
				fmt.Printf("not enough stock for item %d: requested %d, available %d\n", item.ItemID, item.Quantity, current.Stock)
				return nil
			}

			// deduct stock safely
			_, err = q.DecrementItemStock(ctx, item.ItemID, item.Quantity)
			if err != nil {
				fmt.Printf("failed to update stock for item %d: %v\n", item.ItemID, err)
				return nil
			}
		}
	}

	var orderID int
	err = q.InsertOrderReturning(ctx, userID, total, status).Scan(&orderID)
	if err != nil {
		fmt.Printf("failed to insert order: %v\n", err)
		return nil
	}

	for _, item := range items {
		// Note: query.go expects the table to be named line_items here
		_, err = q.InsertLineItem(ctx, orderID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			fmt.Printf("failed to insert line item for item %d: %v\n", item.ItemID, err)
			return nil
		}
	}

	// COMMIT the transaction. Only now does the database save the changes permanently.
	err = tx.Commit(ctx)
	if err != nil {
		fmt.Printf("failed to commit transaction: %v\n", err)
		return nil
	}

	return &models.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
}

func (s *PostgresStore) GetOrdersByUserID(ctx context.Context, userID int) []*models.Order {
	q := Query{DBTX: s.pool}

	// Fetch ALL orders and ALL their items in a single query
	rows, err := q.GetOrdersWithItemsByUserID(ctx, userID)
	if err != nil {
		fmt.Printf("failed to fetch orders for user %d: %v\n", userID, err)
		return nil
	}
	defer rows.Close()

	// Use a map to group the items together by Order ID
	orderMap := make(map[int]*models.Order)

	// Keep track of the order of IDs so we maintain the "ORDER BY id DESC" sorting
	var orderIDs []int

	for rows.Next() {
		var orderID, oUserID, total, itemID, quantity, price int
		var status string

		err := rows.Scan(&orderID, &oUserID, &total, &status, &itemID, &quantity, &price)
		if err != nil {
			fmt.Printf("failed to scan joined order row: %v\n", err)
			continue
		}

		// If this is the first time we've seen this orderID, initialize it in the map
		if _, exists := orderMap[orderID]; !exists {
			orderMap[orderID] = &models.Order{
				ID:     orderID,
				UserID: oUserID,
				Total:  total,
				Status: status,
				Items:  []models.LineItem{},
			}
			orderIDs = append(orderIDs, orderID) // Record the ID to preserve order
		}

		// Append the line item to the correct order in the map
		orderMap[orderID].Items = append(orderMap[orderID].Items, models.LineItem{
			ItemID:   itemID,
			Quantity: quantity,
			Price:    price,
		})
	}

	// Reconstruct the final slice using our preserved sorting order
	var orders []*models.Order
	for _, id := range orderIDs {
		orders = append(orders, orderMap[id])
	}

	return orders
} // Previously, if a user had 50 past orders, the system would hit PostgreSQL 51 times. With this refactor, it hits PostgreSQL exactly 1 time.
