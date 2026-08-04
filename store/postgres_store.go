package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"sort"

	"github.com/jackc/pgx/v5"
)

// PostgresStore is a PostgreSQL-backed store for items, orders, and carts.
type PostgresStore struct {
	conn *pgx.Conn
}

// NewPostgresStore creates a new PostgresStore.
func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
	return &PostgresStore{
		conn: conn,
	}
}

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.conn.Query(ctx, "SELECT id, name, description, price, stock, created_at, updated_at FROM items")
	if err != nil {
		return nil, fmt.Errorf("failed to run query on GetItems: %w", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	var item models.Item
	err := s.conn.QueryRow(ctx, "SELECT id, name, description, price, stock, created_at, updated_at FROM items WHERE id = $1", id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin tx: %w", err)
	}
	defer tx.Rollback(ctx)

	// избежать deadlock
	sort.Slice(items, func(i, j int) bool {
		return items[i].ItemID < items[j].ItemID
	})

	for _, item := range items {
		var stock int
		err = tx.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1 FOR UPDATE", item.ItemID).Scan(&stock)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("item %d not found", item.ItemID)
			}
			return nil, fmt.Errorf("failed to lock item %d: %w", item.ItemID, err)
		}
		if stock < item.Quantity {
			return nil, fmt.Errorf("insufficient stock for item %d: requested %d, available %d", item.ItemID, item.Quantity, stock)
		}
		_, err = tx.Exec(ctx, "UPDATE items SET stock = stock - $1 WHERE id = $2", item.Quantity, item.ItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to update stock for item %d: %w", item.ItemID, err)
		}
	}

	var orderID int
	err = tx.QueryRow(ctx, "INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id", userID, total, status).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range items {
		_, err = tx.Exec(ctx, "INSERT INTO order_items (order_id, item_id, quantity, price) VALUES ($1, $2, $3, $4)", orderID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit tx: %w", err)
	}

	return &models.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var cartID int
	err = tx.QueryRow(ctx, "INSERT INTO carts (user_id) VALUES ($1) ON CONFLICT (user_id) DO UPDATE SET user_id = EXCLUDED.user_id RETURNING id", cart.UserID).Scan(&cartID)
	if err != nil {
		return err
	}
	cart.ID = cartID

	_, err = tx.Exec(ctx, "DELETE FROM cart_items WHERE cart_id = $1", cartID)
	if err != nil {
		return err
	}

	for _, item := range cart.Items {
		_, err = tx.Exec(ctx, "INSERT INTO cart_items (cart_id, item_id, quantity) VALUES ($1, $2, $3)", cartID, item.ItemID, item.Quantity)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart models.Cart

	err := s.conn.QueryRow(
		ctx,
		`SELECT id
		 FROM carts
		 WHERE user_id = $1`,
		userID,
	).Scan(&cart.ID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	cart.UserID = userID

	rows, err := s.conn.Query(
		ctx,
		`SELECT
			ci.item_id,
			ci.quantity,
			i.price
		FROM cart_items ci
		JOIN items i
			ON i.id = ci.item_id
		WHERE ci.cart_id = $1`,
		cart.ID, // <-- здесь должна быть ID корзины
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item models.LineItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Quantity,
			&item.Price,
		); err != nil {
			return nil, err
		}

		cart.Items = append(cart.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.conn.Exec(ctx, "DELETE FROM carts WHERE user_id = $1", userID)
	return err
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	tag, err := s.conn.Exec(ctx, "UPDATE cart_items SET quantity = $1 WHERE item_id = $2 AND cart_id = (SELECT id FROM carts WHERE user_id = $3)", quantity, itemID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	tag, err := s.conn.Exec(ctx, "DELETE FROM cart_items WHERE item_id = $1 AND cart_id = (SELECT id FROM carts WHERE user_id = $2)", itemID, userID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) GetIdempotency(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	var record models.IdempotencyRecord
	err := s.conn.QueryRow(ctx, "SELECT response, status_code, expiry FROM idempotency_keys WHERE key = $1", key).
		Scan(&record.Response, &record.StatusCode, &record.Expiry)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &record, nil
}

func (s *PostgresStore) SaveIdempotency(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	_, err := s.conn.Exec(ctx, "INSERT INTO idempotency_keys (key, response, status_code, expiry) VALUES ($1, $2, $3, $4) ON CONFLICT (key) DO UPDATE SET response = EXCLUDED.response, status_code = EXCLUDED.status_code, expiry = EXCLUDED.expiry",
		key, record.Response, record.StatusCode, record.Expiry)
	return err
}

func (s *PostgresStore) CreateUser(ctx context.Context, username, password string) (*models.User, error) {
	sql := "INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id, created_at"

	var user models.User
	err := s.conn.QueryRow(ctx, sql, username, password).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	user.Username = username

	return &user, nil
}

func (s *PostgresStore) ExistsItem(ctx context.Context, itemID int) (bool, error) {
	sql := `SELECT is_item_in_stock($1)`

	var isItemInStock bool
	err := s.conn.QueryRow(ctx, sql, itemID).Scan(&isItemInStock)
	if err != nil {
		return false, err
	}
	return isItemInStock, nil
}

func (s *PostgresStore) UpdateStock(ctx context.Context, itemID, amountToAdd int) error {
	sql := `CALL increase_item_stock($1, $2)`

	_, err := s.conn.Exec(ctx, sql, itemID, amountToAdd)
	return err
}
