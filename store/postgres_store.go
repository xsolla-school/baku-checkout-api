package store

import (
	"checkout-api/models"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	conn *pgx.Conn
}

// NewPostgresStore creates a Store pre-loaded with seed data.
func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
	s := &PostgresStore{
		conn: conn,
	}
	return s
}

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.conn.Query(ctx, "select * from items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.StockSize, &item.CreatedAt)
		if err != nil {
			// Handle the scan error, potentially breaking the loop or logging and continuing
			fmt.Printf("unable to scan row: %w", err)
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
	// TODO: query a single item with conn.QueryRow()
	var item models.Item
	query := "SELECT id, name, price, stock FROM items WHERE id =$1"
	err := s.conn.QueryRow(ctx, query, id).Scan(&item.ID, &item.Name, &item.Price, &item.StockSize, &item.CreatedAt)
	if err != nil {
		return nil
	}
	return &item
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()
	return nil
}

func (s *PostgresStore) CreateUserCart(cart *models.Cart) {
	// TODO: implement
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) *models.Cart {
	// TODO: implement
	var cart models.Cart
	query := "SELECT id, userID, Items,LasActivity FROM carts WHERE userID=$1"
	err := s.conn.QueryRow(ctx, query, userID)
	if err != nil {
		return nil
	}
	return &cart
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) (bool, error) {
	// TODO: implement
	query := "DELETE FROM carts WHERE userID=$1"
	result, err := s.conn.Exec(ctx, query, userID)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) bool {
	// TODO: implement
	if quantity < 0 {
		return false
	}
	query := "UPDATE cart_items SET quantity=$3 WHERE user_id=$1 AND item_id=$2"
	result, err := s.conn.Exec(ctx, query, userID, itemID, quantity)
	if err != nil {
		return false
	}
	return result.RowsAffected() == 0
}

func (s *PostgresStore) DeleteCartItem(ctx context.Context, userID int, itemID int) bool {
	// TODO: implement
	query := "DELETE FROM carts WHERE userID=$1 AND itemID=$2"
	result, err := s.conn.Exec(ctx, query, userID, itemID)
	if err != nil {
		return false
	}

	return result.RowsAffected() > 0
}
