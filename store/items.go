package store

import (
	"checkout-api/models"
	"database/sql"
	"log"
)

func (store *Store) GetItems() []*models.Item {
	query := `SELECT id, name, category, description, price, stock_size FROM items`
	rows, err := store.db.Query(query)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer rows.Close()
	items := make([]*models.Item, 0, len(store.Items))
	for rows.Next() {
		item := &models.Item{}
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Category,
			&item.Description,
			&item.Price,
			&item.StockSize,
		)
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	query := `SELECT id, name, category, description, price, stock_size FROM items WHERE id = $1`

	item := &models.Item{}
	err := store.db.QueryRow(query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&item.Description,
		&item.Price,
		&item.StockSize,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return nil
	}

	return item
}
