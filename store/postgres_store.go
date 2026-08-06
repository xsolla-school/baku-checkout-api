package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresStore struct {
	pool *pgxpool.Pool
}
type IdempotencyRecord struct {
	Status       string
	ResponseBody []byte
	StatusCode   int
	RequestHash  string
}

type User struct {
	ID           int
	Username     string
	PasswordHash string
	CreatedAt    time.Time
}
type RefreshToken struct {
	ID        int
	UserID    int
	Token     string
	Active    bool
	ExpiresAt time.Time
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*RefreshToken, error) {
	var rt RefreshToken
	err := s.pool.QueryRow(ctx,
		`select id, user_id, token, active, expires_at from refresh_tokens
		 where token = $1 and active = true and expires_at > now()`,
		token,
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.Active, &rt.ExpiresAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query refresh token: %w", err)
	}
	return &rt, nil
}

func (s *PostgresStore) DeactivateRefreshToken(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx,
		"update refresh_tokens set active = false where token = $1",
		token,
	)
	if err != nil {
		return fmt.Errorf("failed to deactivate refresh token: %w", err)
	}
	return nil
}
func (s *PostgresStore) StoreRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	_, err := s.pool.Exec(ctx,
		"insert into refresh_tokens (user_id, token, expires_at) values ($1, $2, $3)",
		userID, token, expiresAt,
	)
	if err != nil {
		return fmt.Errorf("failed to store refresh token: %w", err)
	}
	return nil
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	var user User
	err := s.pool.QueryRow(ctx,
		"select id, username, password_hash, created_at from users where username = $1",
		username,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to query user: %w", err)
	}
	return &user, nil
}

var ErrInsufficientStock = errors.New("insufficient stock")

func (s *PostgresStore) DecrementStock(ctx context.Context, tx pgx.Tx, itemID int, quantity int) error {
	var stock int
	err := tx.QueryRow(ctx,
		"select stock from items where id = $1 for update",
		itemID,
	).Scan(&stock)
	if err != nil {
		return fmt.Errorf("failed to lock item row: %w", err)
	}

	if stock < quantity {
		return ErrInsufficientStock
	}

	_, err = tx.Exec(ctx,
		"update items set stock = stock - $1 where id = $2",
		quantity, itemID,
	)
	if err != nil {
		return fmt.Errorf("failed to decrement stock: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, username string, passwordHash string) (*User, error) {
	var user User
	err := s.pool.QueryRow(ctx,
		"insert into users (username, password_hash) values ($1, $2) returning id, username, password_hash, created_at",
		username, passwordHash,
	).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUsernameTaken
		}
		return nil, fmt.Errorf("failed to insert user: %w", err)
	}
	return &user, nil
}

var ErrUsernameTaken = errors.New("username already taken")

func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.pool.Query(ctx, "select id, name, description, price, stock, created_at from items")
	if err != nil {
		return nil, fmt.Errorf("failed to run query on GetItems: %w", err)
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
		return nil, rows.Err()
	}

	return items, nil
}

func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	row := s.pool.QueryRow(ctx, "select id, name, description, price, stock, created_at from items where id = $1", id)
	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to run query on GetItem: %w", err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			fmt.Printf("rollback error: %s\n", rbErr)
		}
	}()

	var orderID int
	err = tx.QueryRow(ctx,
		"insert into orders (user_id, total, status) values ($1, $2, $3) returning id",
		userID, total, status,
	).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}

	for _, item := range items {
		if err := s.DecrementStock(ctx, tx, item.ItemID, item.Quantity); err != nil {
			return nil, fmt.Errorf("failed to decrement stock for item %d: %w", item.ItemID, err)
		}

		_, err = tx.Exec(ctx,
			"insert into order_items (order_id, item_id, quantity, price) values ($1, $2, $3, $4)",
			orderID, item.ItemID, item.Quantity, item.Price,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to insert order item %d: %w", item.ItemID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	order := &models.Order{
		ID:     orderID,
		UserID: userID,
		Total:  total,
		Status: status,
		Items:  items,
	}

	return order, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer func() {
		if rbErr := tx.Rollback(ctx); rbErr != nil && !errors.Is(rbErr, pgx.ErrTxClosed) {
			fmt.Printf("rollback error: %s\n", rbErr)
		}
	}()

	_, err = tx.Exec(ctx, "insert into carts (user_id) values ($1)", cart.UserID)
	if err != nil {
		return fmt.Errorf("failed to insert cart: %w", err)
	}

	for _, item := range cart.Items {
		_, err = tx.Exec(ctx,
			"insert into cart_items (cart_user_id, item_id, quantity, price) values ($1, $2, $3, $4)",
			cart.UserID, item.ItemID, item.Quantity, item.Price,
		)
		if err != nil {
			return fmt.Errorf("failed to insert cart item %d: %w", item.ItemID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var exists bool
	err := s.pool.QueryRow(ctx, "select exists(select 1 from carts where user_id = $1)", userID).Scan(&exists)
	if err != nil {
		return nil, fmt.Errorf("failed to check cart existence: %w", err)
	}
	if !exists {
		return nil, nil
	}

	rows, err := s.pool.Query(ctx,
		"select item_id, quantity, price from cart_items where cart_user_id = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("failed to query cart items: %w", err)
	}
	defer rows.Close()

	items := make([]models.LineItem, 0)
	for rows.Next() {
		var li models.LineItem
		if err := rows.Scan(&li.ItemID, &li.Quantity, &li.Price); err != nil {
			return nil, fmt.Errorf("unable to scan cart item row: %w", err)
		}
		items = append(items, li)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return &models.Cart{
		ID:     fmt.Sprintf("cart_%d", userID),
		UserID: userID,
		Items:  items,
	}, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	_, err := s.pool.Exec(ctx, "delete from carts where user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("failed to delete cart: %w", err)
	}
	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		"update cart_items set quantity = $1 where cart_user_id = $2 and item_id = $3",
		quantity, userID, itemID,
	)
	if err != nil {
		return false, fmt.Errorf("failed to update cart item: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		"delete from cart_items where cart_user_id = $1 and item_id = $2",
		userID, itemID,
	)
	if err != nil {
		return false, fmt.Errorf("failed to remove cart item: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}
func (s *PostgresStore) ClaimIdempotencyKey(ctx context.Context, key string, requestHash string) (claimed bool, existing *IdempotencyRecord, err error) {
	tag, err := s.pool.Exec(ctx,
		`insert into idempotency_keys (key, request_hash, status) values ($1, $2, 'processing')
		 on conflict (key) do nothing`,
		key, requestHash,
	)
	if err != nil {
		return false, nil, fmt.Errorf("failed to claim idempotency key: %w", err)
	}

	if tag.RowsAffected() > 0 {
		return true, nil, nil
	}

	row := s.pool.QueryRow(ctx,
		`select status, response_body, status_code, request_hash from idempotency_keys where key = $1`,
		key,
	)
	var rec IdempotencyRecord
	if err := row.Scan(&rec.Status, &rec.ResponseBody, &rec.StatusCode, &rec.RequestHash); err != nil {
		return false, nil, fmt.Errorf("failed to fetch existing idempotency key: %w", err)
	}
	return false, &rec, nil
}

func (s *PostgresStore) CompleteIdempotencyKey(ctx context.Context, key string, responseBody []byte, statusCode int) error {
	_, err := s.pool.Exec(ctx,
		`update idempotency_keys set status = 'completed', response_body = $1, status_code = $2 where key = $3`,
		responseBody, statusCode, key,
	)
	if err != nil {
		return fmt.Errorf("failed to complete idempotency key: %w", err)
	}
	return nil
}
