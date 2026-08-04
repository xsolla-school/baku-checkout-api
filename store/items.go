package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
)

func (s *Store) GetItems(ctx context.Context) ([]*models.Item, error) {
	query := `
		SELECT id, name, description, price, stock, created_at
		FROM items`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Stock,
			&item.CreatedAt)

		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan item row", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read item rows", rows.Err())
	}

	return items, nil
}

func (s *Store) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	query := `
		SELECT id, name, description, price, stock, created_at
		FROM items
		WHERE id = $1
	`

	var item models.Item
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Stock,
		&item.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to scan item row", err)
	}

	return &item, nil
}
