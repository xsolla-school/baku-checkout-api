package store

import (
	"checkout-api/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is a postgres store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a Store connected to postgres.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

// GetItems returns all available items from postgres.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.pool.Query(ctx, "select * from items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		var createdAt time.Time
		// mapping to item.StockSize since that's what's used in this repo's models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.StockSize, &createdAt)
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

// todo: implement this method for postgres store later
func (s *PostgresStore) GetItem(id int) *models.Item {
	return nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) CreateItem(item *models.Item) {
}

// todo: implement this method for postgres store later
func (s *PostgresStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	return nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) GetOrdersByUserID(userID int) []*models.Order {
	return nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) CreateUserCart(cart *models.Cart) {
}

// todo: implement this method for postgres store later
func (s *PostgresStore) GetUserCart(userID int) *models.Cart {
	return nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error) {
	return nil, nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) DeleteCartItem(userID int, itemID int) (*models.Cart, bool, error) {
	return nil, false, nil
}

// todo: implement this method for postgres store later
func (s *PostgresStore) DeleteUserCart(userID int) {
}

// todo: implement this method for postgres store later
func (s *PostgresStore) ReserveIdempotencyRecord(key string, requestBody []byte, idempotencyCacheDuration time.Duration) (*models.IdempotencyRecord, string) {
	return nil, ""
}

// todo: implement this method for postgres store later
func (s *PostgresStore) CompleteIdempotencyRecord(record *models.IdempotencyRecord, statusCode int, contentType string, responseBody []byte) {
}
