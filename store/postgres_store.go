package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	conn *pgxpool.Pool
}

func NewPostgresStore(conn *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{conn: conn}
}

// NewPostgresStore creates a Store pre-loaded with seed data.

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context, sortBy, category string) ([]*models.Item, error) {
	rows, err := s.conn.Query(ctx, "select id, name, description, price, stock_size, created_at from items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.StockSize, &item.CreatedAt)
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

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(ctx context.Context, id int) *models.Item {
	var item models.Item
	query := "SELECT id, name, description, price, stock_size, category,created_at FROM items WHERE id =$1"
	err := s.conn.QueryRow(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.StockSize, &item.Category, &item.CreatedAt)
	if err != nil {
		return nil
	}
	return &item
}
func (s *PostgresStore) mockPayment() error {
	if rand.Float32() < 0.5 {
		return errors.New("payment service is unavailable")
	}
	return nil
}
func (s *PostgresStore) processPaymentWithRetry() error {
	maxTry := 3
	backOffTime := 100 * time.Millisecond

	for i := 0; i <= maxTry; i++ {
		err := s.mockPayment()
		if err == nil {
			fmt.Print("payment is successfull  ", i, backOffTime)
			return nil
		}

		fmt.Print("payment is unsuccessful  ", i, backOffTime)
		time.Sleep(backOffTime)
		backOffTime *= 2
	}
	fmt.Print("maximum number of tries reached ")
	return errors.New("maximum number of tries reached  ")

}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, status string) (*models.Order, error) {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()

	if len(items) == 0 {
		return nil, errors.New("cart is empty")
	}
	// beginning
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, err
	}
	fmt.Print("1")
	defer tx.Rollback(ctx)
	fmt.Print("2")
	// select ... for update, locking database
	totalPrice := 0
	var lineItems []models.LineItem

	for _, item := range items {
		query := " SELECT price FROM items WHERE id=$1 FOR UPDATE"
		err := tx.QueryRow(ctx, query, item.ItemID).Scan(&item.Price)
		if err != nil {
			return nil, errors.New("item not found")
		}
		lineItem := models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    item.Price,
		}
		lineItems = append(lineItems, lineItem)
		totalPrice += lineItem.Quantity * lineItem.Price
	}
	if len(lineItems) == 0 {
		return nil, errors.New("cart is empty")
	}
	err = s.processPaymentWithRetry()
	if err != nil {
		return nil, ErrPaymentFailed
	}

	var orderID int
	orderQuery := "INSERT INTO orders (user_id,total_price,status) VALUES ($1, $2, $3) RETURNING id"
	err = tx.QueryRow(ctx, orderQuery, userID, totalPrice, status).Scan(&orderID)
	if err != nil {
		return nil, err
	}
	for _, item := range lineItems {
		itemQuery := "INSERT INTO order_items (order_id,item_id,quantity,price) VALUES ($1, $2, $3, $4)"
		_, err = tx.Exec(ctx, itemQuery, orderID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			return nil, err
		}
	}
	deletCartQuery := "DELETE FROM cart_items WHERE user_id=$1"
	_, err = tx.Exec(ctx, deletCartQuery, userID)
	if err != nil {
		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}

	order := &models.Order{
		ID:         orderID,
		UserID:     userID,
		Items:      lineItems,
		TotalPrice: totalPrice,
		Status:     status,
	}

	return order, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	cartQuery := "INSERT INTO carts (user_id) VALUES ($1) ON CONFLICT (user_id) DO UPDATE SET last_activity = CURRENT_TIMESTAMP RETURNING id"

	err = tx.QueryRow(ctx, cartQuery, cart.UserID).Scan(&cart.ID)
	if err != nil {
		return err
	}

	itemQuery := "INSERT INTO cart_items (cart_id, item_id, quantity) VALUES ($1, $2, $3) ON CONFLICT (cart_id, item_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity"

	for _, item := range cart.Items {
		_, err := tx.Exec(ctx, itemQuery, cart.ID, item.ItemID, item.Quantity)
		if err != nil {
			return err
		}
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart models.Cart
	query := "SELECT id, user_id, last_activity FROM carts WHERE user_id=$1 ORDER BY last_activity DESC LIMIT 1"
	err := s.conn.QueryRow(ctx, query, userID).Scan(&cart.ID, &cart.UserID, &cart.LastActivity)
	if err != nil {
		return nil, err
	}


	itemsQuery := `
        SELECT 
            ci.item_id, 
            ci.quantity, 
            i.price, 
            COALESCE(i.category, '')
        FROM cart_items ci
        JOIN items i ON ci.item_id = i.id
        WHERE ci.cart_id = $1
    `
	rows, err := s.conn.Query(ctx, itemsQuery, cart.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cart.Items = make([]models.LineItem, 0)
	for rows.Next() {
		var item models.LineItem
		if err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price, &item.Category); err != nil {
			return nil, err
		}
		cart.Items = append(cart.Items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}
	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) (bool, error) {

	query := "DELETE FROM carts WHERE user_id=$1"
	result, err := s.conn.Exec(ctx, query, userID)
	if err != nil {
		return false, err
	}
	return result.RowsAffected() > 0, nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	if quantity < 0 {
		return nil, nil
	}
	query := "UPDATE cart_items SET quantity=$3 WHERE item_id=$2 AND cart_id=(SELECT id FROM CARTS WHERE user_id=$1)"
	_, err := s.conn.Exec(ctx, query, userID, itemID, quantity)
	if err != nil {
		return nil, err
	}
	return s.GetUserCart(ctx, userID)
}

func (s *PostgresStore) DeleteCartItem(ctx context.Context, userID int, itemID int) error {
	query := "DELETE FROM cart_items WHERE item_id=$2 AND cart_id=(SELECT id FROM carts WHERE user_id=$1)"
	_, err := s.conn.Exec(ctx, query, userID, itemID)
	return err
}

func (s *PostgresStore) CreateUser(ctx context.Context, req models.SignUpRequest) (*models.User, error) {
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("username or password can not be empty")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	query := "INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id, created_at"
	user := &models.User{
		Username: req.Username,
	}

	err = s.conn.QueryRow(ctx, query, req.Username, string(hashedPassword)).Scan(&user.ID, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return user, nil
}
func (s *PostgresStore) BuyItemWithLock(ctx context.Context, itemID int) (bool, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	var stock int

	err = tx.QueryRow(ctx, "SELECT stock_size FROM items WHERE id=$1 FOR UPDATE ", itemID).Scan(&stock)
	if err != nil {
		return false, err
	}
	if stock < 1 {
		return false, nil
	}
	_, err = tx.Exec(ctx, "UPDATE items SET stock_size =stock_size-1 WHERE id=$1", itemID)
	if err != nil {
		return false, err
	}
	err = tx.Commit(ctx)
	if err != nil {
		return false, err
	}
	return true, nil

}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, email, password FROM users WHERE email = $1`
	var user models.User
	err := s.conn.QueryRow(ctx, query, email).Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (s *PostgresStore) SaveRefreshToken(ctx context.Context, userID string, token string, expiresAt time.Time) error {
	query := "INSERT INTO refresh_tokens (user_id, token, expires_at)\n\t\tVALUES ($1, $2, $3)"
	_, err := s.conn.Exec(ctx, query, userID, token, expiresAt)
	return err
}
func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	query := "SELECT id, username, password FROM users WHERE username = $1"

	err := s.conn.QueryRow(ctx, query, username).Scan(&user.ID, &user.Username, &user.Password)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
func (s *PostgresStore) RotateRefreshToken(ctx context.Context, oldToken string, newToken string) (string, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var userID string
	var expiresAt time.Time

	err = tx.QueryRow(ctx, "SELECT user_id, expires_at FROM refresh_tokens WHERE token = $1", oldToken).Scan(&userID, &expiresAt)
	if err != nil {
		return "", errors.New("invalid refresh token")
	}

	if time.Now().After(expiresAt) {
		return "", errors.New("refresh token expired")
	}

	_, err = tx.Exec(ctx, "DELETE FROM refresh_tokens WHERE token = $1", oldToken)
	if err != nil {
		return "", err
	}

	newExpiresAt := time.Now().Add(7 * 24 * time.Hour)
	_, err = tx.Exec(ctx, "INSERT INTO refresh_tokens (user_id, token, expires_at) VALUES ($1, $2, $3)", userID, newToken, newExpiresAt)
	if err != nil {
		return "", err
	}

	return userID, tx.Commit(ctx)
}

func (s *PostgresStore) GetOrderHistory(ctx context.Context, userId int) []*models.Order {
	//TODO implement me
	panic("implement me")
}
func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) (*IdempotencyRecord, error) {
	var rec IdempotencyRecord

	query := "SELECT response_code, response_body FROM idempotency_keys WHERE response_key = $1"

	err := s.conn.QueryRow(ctx, query, key).Scan(&rec.StatusCode, &rec.ResponseBody)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) || err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, err
	}

	return &rec, nil
}

func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, rec *IdempotencyRecord) error {
	query := " INSERT INTO idempotency_keys (response_key, response_code, response_body)\n        VALUES ($1, $2, $3)\n        ON CONFLICT (response_key) DO NOTHING"
	_, err := s.conn.Exec(ctx, query, key, rec.StatusCode, rec.ResponseBody)
	return err
}
