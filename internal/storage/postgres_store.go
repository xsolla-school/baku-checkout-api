package store

import (
	"context"
	"fmt"

	"checkout-api/internal/models"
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
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
		if err != nil {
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
func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	// TODO: query a single item with conn.QueryRow()
	row := s.conn.QueryRow(ctx, "select * from items where id=$1", id)

	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("%w: failed to run query on GetItem", err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	if status == "paid" {
		for _, item := range items {
			var stock int
			err = tx.QueryRow(
				ctx,
				"select stock from items where id = $1 for update",
				item.ItemID,
			).Scan(&stock)
			if err != nil {
				if err == pgx.ErrNoRows {
					return nil, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
				}
				return nil, fmt.Errorf("failed to lock item stock: %w", err)
			}
			if stock < item.Quantity {
				return nil, fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID)
			}
		}
	}

	var orderID int
	err = tx.QueryRow(
		ctx,
		"insert into orders (user_id, total, status) values ($1, $2, $3) returning id",
		userID,
		total,
		status,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range items {
		_, err = tx.Exec(
			ctx,
			"insert into order_items (order_id, item_id, price, quantity) values ($1, $2, $3, $4)",
			orderID,
			item.ItemID,
			item.Price,
			item.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item: %w", err)
		}
	}

	if status == "paid" {
		for _, item := range items {
			_, err := tx.Exec(
				ctx,
				"update items set stock = stock - $1 where id = $2",
				item.Quantity,
				item.ItemID,
			)
			if err != nil {
				return nil, fmt.Errorf("failed to update item stock: %w", err)
			}
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	order := &models.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	return order, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	// TODO: implement
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "insert into carts (id, user_id) values ($1, $2)", cart.ID, cart.UserID)
	if err != nil {
		return fmt.Errorf("failed to insert cart: %w", err)
	}

	for _, item := range cart.Items {
		_, err = tx.Exec(
			ctx,
			"insert into cart_items (cart_id, item_id, price, quantity) values ($1, $2, $3, $4)",
			cart.ID,
			item.ItemID,
			item.Price,
			item.Quantity,
		)
		if err != nil {
			return fmt.Errorf("failed to insert cart item: %w", err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart models.Cart

	err := s.conn.QueryRow(ctx, "select id, user_id from carts where user_id = $1", userID).
		Scan(&cart.ID, &cart.UserID)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrCartNotFound
		}
		return nil, fmt.Errorf("%w: failed to run query on GetUserCart", err)
	}

	rows, err := s.conn.Query(ctx, "select item_id, quantity, price from cart_items where cart_id = $1", cart.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetUserCart items", err)
	}
	defer rows.Close()

	var items []models.LineItem
	for rows.Next() {
		var item models.LineItem
		err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price)
		if err != nil {
			return nil, fmt.Errorf("unable to scan cart item row: %w", err)
		}
		items = append(items, item)
	}

	if rows.Err() != nil {
		return nil, rows.Err()
	}

	cart.Items = items

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.conn.Exec(ctx, "delete from carts where user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete cart: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	// TODO: implement
	result, err := s.conn.Exec(ctx, `UPDATE cart_items SET quantity = $1 
            WHERE cart_id = (
			SELECT id
			FROM carts
			WHERE user_id = $2
		) AND item_id = $3
	`, quantity, userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to update cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, ErrCartItemNotFound
	}

	return true, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	result, err := s.conn.Exec(ctx, `
		DELETE FROM cart_items
		WHERE cart_id = (
			SELECT id
			FROM carts
			WHERE user_id = $1
		) AND item_id = $2
	`, userID, itemID)
	if err != nil {
		return false, fmt.Errorf("failed to remove cart item: %w", err)
	}

	if result.RowsAffected() == 0 {
		return false, ErrCartItemNotFound
	}

	return true, nil
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	row := s.conn.QueryRow(ctx, "select id, username, password, created_at from users where username = $1", username)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, fmt.Errorf("failed to get user by username: %w", err)
	}

	return &user, nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, username string, password string) (*models.User, error) {
	row := s.conn.QueryRow(
		ctx,
		"insert into users (username, password) values ($1, $2) returning id, username, password, created_at",
		username,
		password,
	)

	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create user: %w", err)
	}

	return &user, nil
}

func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	row := s.conn.QueryRow(
		ctx,
		"select response_body, status_code, expires_at from idempotency_keys where idempotency_key = $1",
		key,
	)

	var record models.IdempotencyRecord
	err := row.Scan(&record.Response, &record.StatusCode, &record.Expiry)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get idempotency record: %w", err)
	}

	return &record, nil
}

func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	_, err := s.conn.Exec(
		ctx,
		`insert into idempotency_keys (idempotency_key, response_body, status_code, expires_at)
		values ($1, $2, $3, $4)
		on conflict (idempotency_key)
		do update set
			response_body = excluded.response_body,
			status_code = excluded.status_code,
			expires_at = excluded.expires_at`,
		key,
		record.Response,
		record.StatusCode,
		record.Expiry,
	)
	if err != nil {
		return fmt.Errorf("failed to save idempotency record: %w", err)
	}

	return nil
}
