package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	q := Query{DBTX: s.pool}
	rows, err := q.GetItems(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
		if err != nil {
			// Handle the scan error, potentially breaking the loop or logging and continuing
			fmt.Printf("unable to scan row: %v\n", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, err
	}

	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(ctx context.Context, id int) *models.Item {
	var item models.Item
	q := Query{DBTX: s.pool}
	err := q.GetItemByID(ctx, id).Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)

	if err != nil {
		return nil // If the item doesn't exist, return nil just like the map did
	}

	return &item
}

func (s *PostgresStore) GetItemsByIDs(ctx context.Context, ids []int) ([]*models.Item, error) {
	if len(ids) == 0 {
		return []*models.Item{}, nil
	}

	q := Query{DBTX: s.pool}
	rows, err := q.GetItemsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch items by ids: %w", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt); err == nil {
			items = append(items, &item)
		}
	}

	return items, nil
}
