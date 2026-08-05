package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/jackc/pgx/v5"
)

type PostgresStore struct {
	conn *pgx.Conn
}

func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
	return &PostgresStore{conn: conn}
}

func (s *PostgresStore) GetConn() *pgx.Conn {
	return s.conn
}

func (s *PostgresStore) GetItems(ctx context.Context, category string, sortBy string) ([]*models.Item, error) {
	query := "SELECT id, name, description, price, stock, category, created_at FROM items WHERE 1=1"
	args := []any{}
	argID := 1

	if category != "" {
		query += fmt.Sprintf(" AND category = $%d", argID)
		args = append(args, category)
		argID++
	}
	if sortBy == "price" {
		query += " ORDER BY price DESC"
	}

	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.Category, &item.CreatedAt); err == nil {
			items = append(items, &item)
		}
	}
	return items, nil
}

func (s *PostgresStore) GetUsers() []*models.User {
	rows, err := s.conn.Query(context.Background(), "SELECT id, username, password FROM users")
	if err != nil {
		return nil
	}
	defer rows.Close()

	var users []*models.User
	for rows.Next() {
		var user models.User
		if err := rows.Scan(&user.ID, &user.Name, &user.Password); err == nil {
			user.Email = user.Name + "@example.com"
			users = append(users, &user)
		}
	}
	return users
}

func (s *PostgresStore) GetUserByID(id int) *models.User {
	var user models.User
	err := s.conn.QueryRow(context.Background(), "SELECT id, username, password FROM users WHERE id = $1", id).Scan(&user.ID, &user.Name, &user.Password)
	if err != nil {
		return nil
	}
	user.Email = user.Name + "@example.com"
	return &user
}

func (s *PostgresStore) fetchOrders(query string, args ...any) []*models.Order {
	rows, err := s.conn.Query(context.Background(), query, args...)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.Total, &order.Status); err == nil {
			orders = append(orders, &order)
		}
	}

	for _, order := range orders {
		itemRows, _ := s.conn.Query(context.Background(), "SELECT item_id, quantity, price FROM order_items WHERE order_id = $1", order.ID)
		for itemRows.Next() {
			var li models.LineItem
			if err := itemRows.Scan(&li.ItemID, &li.Quantity, &li.Price); err == nil {
				order.Items = append(order.Items, li)
			}
		}
		itemRows.Close()
	}
	return orders
}

func (s *PostgresStore) GetOrders() []*models.Order {
	return s.fetchOrders("SELECT id, user_id, total, status FROM orders")
}

func (s *PostgresStore) GetOrdersByUserID(userID int) []*models.Order {
	return s.fetchOrders("SELECT id, user_id, total, status FROM orders WHERE user_id = $1", userID)
}

func (s *PostgresStore) GetItem(id int) *models.Item {
	ctx := context.Background()
	var item models.Item
	err := s.conn.QueryRow(ctx, "SELECT id, name, description, price, stock, created_at FROM items WHERE id = $1", id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		return nil
	}
	return &item
}

func (s *PostgresStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	ctx := context.Background()
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil
	}
	defer tx.Rollback(ctx)

	var orderID int
	err = tx.QueryRow(ctx, "INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id", userID, total, status).Scan(&orderID)
	if err != nil {
		return nil
	}

	for _, item := range items {
		if status == "paid" {
			var currentStock int
			err = tx.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1 FOR UPDATE", item.ItemID).Scan(&currentStock)
			if err != nil || currentStock < item.Quantity {
				return nil
			}
			_, err = tx.Exec(ctx, "UPDATE items SET stock = stock - $1 WHERE id = $2", item.Quantity, item.ItemID)
			if err != nil {
				return nil
			}
		}

		_, err = tx.Exec(ctx, "INSERT INTO order_items (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)",
			orderID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			return nil
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil
	}

	return &models.Order{
		ID:     orderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
}

func (s *PostgresStore) CreateUserCart(cart *models.Cart) {
	ctx := context.Background()
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return
	}
	defer tx.Rollback(ctx)

	_, _ = tx.Exec(ctx, "INSERT INTO carts (user_id, cart_id, updated_at) VALUES ($1, $2, NOW()) ON CONFLICT (user_id) DO UPDATE SET updated_at = NOW()", cart.UserID, cart.ID)
	for _, item := range cart.Items {
		_, _ = tx.Exec(ctx, "INSERT INTO cart_items (user_id, item_id, quantity, price) VALUES ($1, $2, $3, $4) ON CONFLICT (user_id, item_id) DO UPDATE SET quantity = cart_items.quantity + EXCLUDED.quantity", cart.UserID, item.ItemID, item.Quantity, item.Price)
	}
	_ = tx.Commit(ctx)
}

func (s *PostgresStore) GetUserCart(userID int) *models.Cart {
	ctx := context.Background()
	var cartID string
	var updatedAt time.Time

	err := s.conn.QueryRow(ctx, "SELECT cart_id, updated_at FROM carts WHERE user_id = $1", userID).Scan(&cartID, &updatedAt)
	if err != nil {
		return nil
	}

	if time.Since(updatedAt) > 30*time.Minute {
		s.DeleteUserCart(userID)
		return nil
	}

	rows, err := s.conn.Query(ctx, "SELECT item_id, quantity, price FROM cart_items WHERE user_id = $1", userID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var items []models.LineItem
	for rows.Next() {
		var item models.LineItem
		if err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price); err == nil {
			items = append(items, item)
		}
	}

	return &models.Cart{
		ID:     cartID,
		UserID: userID,
		Items:  items,
	}
}

func (s *PostgresStore) DeleteUserCart(userID int) {
	_, _ = s.conn.Exec(context.Background(), "DELETE FROM carts WHERE user_id = $1", userID)
}

func (s *PostgresStore) UpdateCartItem(userID int, itemID int, quantity int) bool {
	tag, _ := s.conn.Exec(context.Background(), "UPDATE cart_items SET quantity = $1 WHERE user_id = $2 AND item_id = $3", quantity, userID, itemID)
	if tag.RowsAffected() > 0 {
		_, _ = s.conn.Exec(context.Background(), "UPDATE carts SET updated_at = NOW() WHERE user_id = $1", userID)
		return true
	}
	return false
}

func (s *PostgresStore) RemoveCartItem(userID int, itemID int) bool {
	tag, _ := s.conn.Exec(context.Background(), "DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2", userID, itemID)
	if tag.RowsAffected() > 0 {
		_, _ = s.conn.Exec(context.Background(), "UPDATE carts SET updated_at = NOW() WHERE user_id = $1", userID)
		return true
	}
	return false
}

type IdempotencyRecord struct {
	StatusCode   int
	ResponseBody []byte
	RequestBody  []byte
	CreatedAt    time.Time
}

func (s *PostgresStore) GetIdempotency(key string) (*IdempotencyRecord, bool) {
	var record IdempotencyRecord
	err := s.conn.QueryRow(context.Background(), "SELECT status_code, response_body, request_body, created_at FROM idempotency WHERE key = $1", key).
		Scan(&record.StatusCode, &record.ResponseBody, &record.RequestBody, &record.CreatedAt)
	if err != nil {
		return nil, false
	}

	if time.Since(record.CreatedAt) > 24*time.Hour {
		_, _ = s.conn.Exec(context.Background(), "DELETE FROM idempotency WHERE key = $1", key)
		return nil, false
	}

	return &record, true
}

func (s *PostgresStore) SaveIdempotency(key string, statusCode int, responseBody []byte, requestBody []byte) {
	_, _ = s.conn.Exec(context.Background(),
		"INSERT INTO idempotency (key, status_code, response_body, request_body, created_at) VALUES ($1, $2, $3, $4, NOW()) ON CONFLICT (key) DO NOTHING",
		key, statusCode, responseBody, requestBody)
}

type PaymentResult struct {
	Success  bool   `json:"success"`
	Attempts int    `json:"attempts"`
	Error    string `json:"error,omitempty"`
}

func MockPayment() error {
	if rand.Intn(2) == 1 {
		return errors.New("payment gateway timeout")
	}
	return nil
}

func (s *PostgresStore) ProcessPaymentWithRetries() PaymentResult {
	backoff := 100 * time.Millisecond
	const maxRetries = 3

	for i := 0; i < maxRetries; i++ {
		attempts := i + 1
		err := MockPayment()
		if err == nil {
			return PaymentResult{Success: true, Attempts: attempts}
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return PaymentResult{Success: false, Attempts: maxRetries, Error: "payment gateway timeout"}
}
