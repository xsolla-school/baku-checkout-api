package store

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrUserExists is returned when a username is already registered.
var ErrUserExists = errors.New("user already exists")

// ErrUserNotFound is returned when no user matches the given username.
var ErrUserNotFound = errors.New("user not found")

type PostgresStore struct {
	db *pgxpool.Pool
}

func NewPostgresStore(db *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{
		db: db,
	}
}

func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.db.Query(ctx, "SELECT * FROM items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
		if err != nil {
			fmt.Printf("unable to scan row: %v", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, err
	}

	return items, nil
}

func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	row := s.db.QueryRow(ctx,
		"SELECT id, name, description, price, stock, created_at, updated_at FROM items WHERE id = $1", id)

	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("unable to scan item: %w", err)
	}

	return &item, nil
}

func (s *PostgresStore) ItemInStock(ctx context.Context, itemID, needed int) (bool, error) {
	var inStock bool
	err := s.db.QueryRow(ctx,
		"SELECT item_in_stock($1, $2)", itemID, needed).
		Scan(&inStock)
	if err != nil {
		return false, fmt.Errorf("failed to check stock: %w", err)
	}

	return inStock, nil
}

func (s *PostgresStore) IncreaseStock(ctx context.Context, itemID, amount int) error {
	_, err := s.db.Exec(ctx, "CALL increase_stock($1, $2)", itemID, amount)
	if err != nil {
		return fmt.Errorf("failed to increase stock: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin order transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var orderID int
	err = tx.QueryRow(ctx,
		"INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id",
		userID, total, status).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range items {
		if _, err := tx.Exec(ctx,
			"INSERT INTO order_items (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)",
			orderID, item.ItemID, item.Price, item.Quantity); err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit order: %w", err)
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
	tx, err := s.db.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin cart transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, "INSERT INTO carts (id, user_id) VALUES ($1, $2)", cart.ID, cart.UserID); err != nil {
		return fmt.Errorf("failed to create cart: %w", err)
	}

	for _, item := range cart.Items {
		if _, err := tx.Exec(ctx,
			"INSERT INTO cart_items (user_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)",
			cart.UserID, item.ItemID, item.Price, item.Quantity); err != nil {
			return fmt.Errorf("failed to add item to cart: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit cart: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart models.Cart
	err := s.db.QueryRow(ctx, "SELECT id, user_id FROM carts WHERE user_id = $1", userID).
		Scan(&cart.ID, &cart.UserID)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query cart: %w", err)
	}

	rows, err := s.db.Query(ctx,
		"SELECT item_id, price, quantity FROM cart_items WHERE user_id = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query cart items: %w", err)
	}
	defer rows.Close()

	cart.Items = make([]models.LineItem, 0)
	for rows.Next() {
		var item models.LineItem
		if err := rows.Scan(&item.ItemID, &item.Price, &item.Quantity); err != nil {
			return nil, fmt.Errorf("unable to scan cart item: %w", err)
		}
		cart.Items = append(cart.Items, item)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	if _, err := s.db.Exec(ctx, "DELETE FROM carts WHERE user_id = $1", userID); err != nil {
		return fmt.Errorf("failed to delete cart: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	tag, err := s.db.Exec(ctx,
		"UPDATE cart_items SET quantity = $1 WHERE user_id = $2 AND item_id = $3",
		quantity, userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to update cart item: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	tag, err := s.db.Exec(ctx,
		"DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2", userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to remove cart item: %w", err)
	}

	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) CreateIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	_, err := s.db.Exec(ctx,
		`INSERT INTO idempotency_records (key, status_code, response, expiry)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (key) DO UPDATE
		 SET status_code = EXCLUDED.status_code, response = EXCLUDED.response, expiry = EXCLUDED.expiry`,
		key, record.StatusCode, record.Response, record.Expiry)
	if err != nil {
		return fmt.Errorf("failed to create idempotency record: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	var record models.IdempotencyRecord
	err := s.db.QueryRow(ctx,
		"SELECT status_code, response, expiry FROM idempotency_records WHERE key = $1", key).
		Scan(&record.StatusCode, &record.Response, &record.Expiry)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query idempotency record: %w", err)
	}

	return &record, nil
}

func (s *PostgresStore) DeleteIdempotencyRecord(ctx context.Context, key string) error {
	if _, err := s.db.Exec(ctx, "DELETE FROM idempotency_records WHERE key = $1", key); err != nil {
		return fmt.Errorf("failed to delete idempotency record: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, username string, passwordHash string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(ctx,
		`INSERT INTO users (username, password) VALUES ($1, $2)
		 ON CONFLICT (username) DO NOTHING
		 RETURNING id, created_at`,
		username, passwordHash).
		Scan(&user.ID, &user.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrUserExists
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	user.Username = username
	user.Password = passwordHash
	return &user, nil
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := s.db.QueryRow(ctx,
		`SELECT id, username, password, created_at FROM users WHERE username = $1`,
		username).
		Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err == pgx.ErrNoRows {
		return nil, ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to query user: %w", err)
	}

	return &user, nil
}
