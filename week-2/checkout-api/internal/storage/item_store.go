package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.conn.Query(ctx, "SELECT id, name, description, price, stock, created_at FROM items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
		if err != nil {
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

func (s *PostgresStore) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	var item models.Item

	err := s.conn.QueryRow(
		ctx,
		"SELECT id, name, description, price, stock, created_at FROM items WHERE id = $1",
		id,
	).Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("unable to scan row: %w", err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateItem(ctx context.Context, item *models.Item) error {
	query := `INSERT INTO items (name, description, price, stock, created_at) 
			  VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := s.conn.QueryRow(ctx, query, item.Name, item.Description, item.Price, item.Stock, item.CreatedAt).Scan(&item.ID)
	if err != nil {
		return fmt.Errorf("failed to create item: %w", err)
	}
	return nil
}

func (s *PostgresStore) UpdateItem(ctx context.Context, item *models.Item) error {
	query := `UPDATE items SET name = $1, description = $2, price = $3, stock = $4 WHERE id = $5`
	_, err := s.conn.Exec(ctx, query, item.Name, item.Description, item.Price, item.Stock, item.ID)
	if err != nil {
		return fmt.Errorf("failed to update item: %w", err)
	}
	return nil
}

func (s *PostgresStore) DeleteItem(ctx context.Context, id int) error {
	query := `DELETE FROM items WHERE id = $1`
	_, err := s.conn.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}
	return nil
}
