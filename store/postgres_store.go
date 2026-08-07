package store

import (
	"checkout-api/models"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"golang.org/x/crypto/bcrypt"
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

var (
	ErrCartNotFound      = errors.New("cart not found")
	ErrUserNotFound      = errors.New("user not found")
	ErrCartAlreadyExists = errors.New("cart already exists")
	ErrItemNotFound      = errors.New("item not found")
	ErrUsernameTaken     = errors.New("username taken")
)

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
func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	row := s.conn.QueryRow(ctx, "select * from items where id = $1", id)
	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("item %d not found: %w", id, err)
		}
		return nil, fmt.Errorf("failed to get item %d: %w", id, err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	var order models.Order
	err = tx.QueryRow(ctx,
		`insert into orders (user_id, total, status)
			  values ($1, $2, $3)
			  returning id, user_id, total, status`, userID, total, status).Scan(&order.ID, &order.UserID, &order.Total, &order.Status)
	if err != nil {
		return nil, fmt.Errorf("failed to insert order: %w", err)
	}
	for _, item := range items {
		_, err := tx.Exec(ctx,
			`insert into order_items (order_id, item_id, quantity, price)
			values ($1, $2, $3, $4)`, order.ID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			return nil, fmt.Errorf("failed to insert line item for item %d: %w", item.ItemID, err)
		}
		_, err = tx.Exec(ctx, `update items set stock = stock - $1 where id=$2`, item.Quantity, item.ItemID)
		if err != nil {
			return nil, fmt.Errorf("failed to update stock size for item %d: %w", item.ItemID, err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	order.Items = items
	return &order, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) (*models.Cart, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	var userExists bool
	cartID := cart.ID
	userID := cart.UserID
	lineItems := cart.Items
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&userExists)
	if err != nil {
		return nil, fmt.Errorf("failed to verify user: %w", err)
	}
	if !userExists {
		return nil, ErrUserNotFound
	}
	var cartExists bool
	err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM carts WHERE user_id = $1)`, userID).Scan(&cartExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check existing carts: %w", err)
	}
	if cartExists {
		c, _ := s.GetUserCart(ctx, userID)
		return c, ErrCartAlreadyExists
	}
	var c models.Cart
	err = tx.QueryRow(ctx,
		`INSERT INTO carts (id, user_id) VALUES ($1, $2) RETURNING id, user_id`, cartID, userID).Scan(&c.ID, &c.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to insert cart: %w", err)
	}
	c.Items = make([]models.LineItem, 0, len(lineItems))
	for _, item := range lineItems {
		var inserted models.LineItem
		err := tx.QueryRow(ctx,
			`INSERT INTO line_items (cart_id, item_id, quantity, price) 
             VALUES ($1, $2, $3, $4) 
             RETURNING item_id, quantity, price`, cartID, item.ItemID, item.Quantity, item.Price).
			Scan(&inserted.ItemID, &inserted.Quantity, &inserted.Price)
		if err != nil {
			return nil, fmt.Errorf("failed to insert line item: %w", err)
		}
		c.Items = append(c.Items, inserted)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}
	return &c, nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	rows, err := s.conn.Query(ctx,
		`select c.id, c.user_id, li.item_id, li.quantity, li.price from carts c 
				join line_items li on c.id = li.cart_id
				where c.user_id = $1`, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetUserCart", err)
	}
	defer rows.Close()
	var lineItems []models.LineItem
	var cart models.Cart
	for rows.Next() {
		var lineItem models.LineItem
		err := rows.Scan(&cart.ID, &cart.UserID, &lineItem.ItemID, &lineItem.Quantity, &lineItem.Price)
		if err != nil {
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		lineItems = append(lineItems, lineItem)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("error iterating rows in GetUserCart: %w", err)
	}
	if cart.ID == "" {
		return nil, fmt.Errorf("%w for user %d", ErrCartNotFound, userID)
	}
	cart.Items = lineItems

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	result, err := s.conn.Exec(ctx, "delete from carts where user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("%w: failed to run query on deleteCart", err)
	}
	if result.RowsAffected() == 0 {
		return ErrCartNotFound
	}
	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	var userExists bool
	err := s.conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&userExists)
	if err != nil {
		return false, fmt.Errorf("check user existence: %w", err)
	}
	if !userExists {
		return false, ErrUserNotFound
	}

	var cartID string
	err = s.conn.QueryRow(ctx, `SELECT id FROM carts WHERE user_id = $1`, userID).Scan(&cartID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrCartNotFound
		}
		return false, fmt.Errorf("get user cart: %w", err)
	}

	result, err := s.conn.Exec(ctx,
		`UPDATE line_items 
		SET quantity = $1 
		WHERE cart_id = $2 AND item_id = $3`, quantity, cartID, itemID)
	if err != nil {
		return false, fmt.Errorf("update line item quantity: %w", err)
	}
	if result.RowsAffected() == 0 {
		return false, ErrItemNotFound
	}

	return true, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	var userExists bool
	err := s.conn.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE id = $1)`, userID).Scan(&userExists)
	if err != nil {
		return false, fmt.Errorf("check user existence: %w", err)
	}
	if !userExists {
		return false, ErrUserNotFound
	}
	var cartID string
	err = s.conn.QueryRow(ctx, `SELECT id FROM carts WHERE user_id = $1`, userID).Scan(&cartID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrCartNotFound
		}
		return false, fmt.Errorf("get user cart: %w", err)
	}
	var newQuantity int
	err = s.conn.QueryRow(ctx,
		`UPDATE line_items 
		SET quantity = quantity - 1 
		WHERE cart_id = $1 AND item_id = $2 
		RETURNING quantity`, cartID, itemID).Scan(&newQuantity)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, ErrItemNotFound
		}
		return false, fmt.Errorf("decrement quantity: %w", err)
	}
	if newQuantity <= 0 {
		_, err = s.conn.Exec(ctx, `DELETE FROM line_items WHERE cart_id = $1 AND item_id = $2`, cartID, itemID)
		if err != nil {
			return false, fmt.Errorf("delete empty line item: %w", err)
		}
		var remainingItems int
		err = s.conn.QueryRow(ctx, `SELECT COUNT(*) FROM line_items WHERE cart_id = $1`, cartID).Scan(&remainingItems)
		if err != nil {
			return false, fmt.Errorf("check remaining line items: %w", err)
		}

		if remainingItems == 0 {
			_, err = s.conn.Exec(ctx, `DELETE FROM carts WHERE id = $1`, cartID)
			if err != nil {
				return false, fmt.Errorf("delete empty cart: %w", err)
			}
		}
	}

	return true, nil
}

func (s *PostgresStore) SignUp(ctx context.Context, email string, password string) error {
	hashedPassword, err := hashPassword(password)
	if err != nil {
		fmt.Errorf("error occurred during hashing the password")
	}
	_, err = s.conn.Exec(ctx, `INSERT INTO users(email, password_hash) values ($1, $2)`, email, hashedPassword)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return ErrUsernameTaken
		}
		fmt.Println(err)
		return fmt.Errorf("insert new user: %w", err)
	}
	return nil
}

func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	var rec models.IdempotencyRecord
	err := s.conn.QueryRow(ctx,
		`SELECT response, status_code, expiry 
         FROM idempotency_records 
         WHERE idempotency_key = $1 AND expiry > NOW()`, key).Scan(&rec.Response, &rec.StatusCode, &rec.Expiry)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("get idempotency record: %w", err)
	}

	return &rec, nil
}

func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, rec *models.IdempotencyRecord) error {
	query :=
		`INSERT INTO idempotency_records (idempotency_key, response, status_code, expiry)
        VALUES ($1, $2, $3, $4)
        ON CONFLICT (idempotency_key) 
        DO UPDATE SET response = EXCLUDED.response, status_code = EXCLUDED.status_code, expiry = EXCLUDED.expiry;`
	_, err := s.conn.Exec(ctx, query, key, rec.Response, rec.StatusCode, rec.Expiry)
	if err != nil {
		return fmt.Errorf("save idempotency record: %w", err)
	}
	return nil
}

func (s *PostgresStore) CheckIfEnoughItem(ctx context.Context, itemID int, quantity int) (bool, error) {
	var isEnough bool
	err := s.conn.QueryRow(ctx, "SELECT (stock >= $1) FROM items WHERE id = $2", quantity, itemID).Scan(&isEnough)
	if err != nil {
		return false, err
	}
	return isEnough, nil
}

func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(bytes), nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := s.conn.QueryRow(ctx, "SELECT id, email, password_hash FROM users WHERE email = $1", email).Scan(&user.ID, &user.Email, &user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("failed to execute getUserByEmail query")
	}
	return &user, nil
}

func (s *PostgresStore) SaveRefreshToken(ctx context.Context, userID int, token string, expiry time.Time) error {
	_, err := s.conn.Exec(ctx, "INSERT INTO refresh_tokens(user_id, token, expiry) values ($1, $2, $3)", userID, token, expiry)
	if err != nil {
		return fmt.Errorf("failed to insert refresh token")
	}
	return nil
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var refreshToken models.RefreshToken
	err := s.conn.QueryRow(ctx, "SELECT user_id, token, expiry FROM refresh_tokens WHERE token = $1", token).Scan(&refreshToken.UserID, &refreshToken.Token, &refreshToken.Expiry)
	if err != nil {
		return nil, fmt.Errorf("failed to execute getRefreshToken query")
	}
	return &refreshToken, nil
}

func (s *PostgresStore) DeleteRefreshToken(ctx context.Context, token string) error {
	_, err := s.conn.Exec(ctx, "DELETE FROM refresh_tokens WHERE token = $1", token)
	if err != nil {
		return fmt.Errorf("failed to execute deleteRefreshToken query")
	}
	return nil
}

func (s *PostgresStore) GetEmailByUserID(ctx context.Context, userID int) (string, error) {
	var email string
	err := s.conn.QueryRow(ctx, "SELECT email FROM users WHERE id = $1", userID).Scan(&email)
	if err != nil {
		return "", fmt.Errorf("failed to execute getUserByEmail query")
	}
	return email, nil
}
