package store

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

func (s *Store) GetItems(ctx context.Context, category, sort string) ([]*models.Item, error) {
	query := "SELECT id, name, category, description, price, stock FROM items WHERE 1=1"
	args := []any{}

	if category != "" {
		query += " AND category = $1"
		args = append(args, category)
	}
	if sort == "price" {
		query += " ORDER BY price"
	}
	if sort == "id" {
		query += " ORDER BY id"
	}

	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
	}
	defer rows.Close()

	var items []*models.Item

	for rows.Next() {
		var item models.Item
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Category,
			&item.Description,
			&item.Price,
			&item.Stock); err != nil {

			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	query := "SELECT id, name, category, description, price, stock FROM items WHERE id = $1"

	row := s.conn.QueryRow(ctx, query, id)

	item := &models.Item{}

	if err := row.Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&item.Description,
		&item.Price,
		&item.Stock,
	); err != nil {
		return nil, fmt.Errorf("scan item by id: %w", err)
	}

	return item, nil
}

func (s *Store) UpdateStock(ctx context.Context, id int, stock int) error {

	query := "UPDATE items SET stock = $1 WHERE id = $2"

	_, err := s.conn.Exec(ctx, query, stock, id)

	if err != nil {
		return fmt.Errorf("update stock: %w", err)
	}

	return nil
}
