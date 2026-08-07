package store

import (
	"checkout-api/models"
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
	"strings"
	"time"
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
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.Category, &item.CreatedAt, &item.UpdatedAt)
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
	// TODO: query a single item with conn.QueryRow()
	row := s.conn.QueryRow(ctx, "SELECT i.* from ITEMS i WHERE id=$1", id)
	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.Category,
		&item.CreatedAt, &item.UpdatedAt)
	if err != nil {
		fmt.Printf("unable to scan row: %w", err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, items []models.LineItem, userID int, total int, status string) *models.Order {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()
	tx, err := s.conn.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return nil
	}
	defer tx.Rollback(ctx)
	var orderID int
	err = tx.QueryRow(ctx,
		`
		INSERT INTO orders(user_id, total_price, status)
		VALUES($1, $2, $3)
		RETURNING id
		`,
		userID,
		total,
		status,
	).Scan(&orderID)

	if err != nil {
		return nil
	}
	for _, item := range items {
		_, err := tx.Exec(ctx, `
INSERT INTO order_items(order_id, item_id, quantity, price) 
VALUES($1,$2,$3,$4)
`,
			orderID,
			item.ItemID,
			item.Quantity,
			item.Price,
		)
		if err != nil {
			return nil
		}
	}
	err = tx.Commit(ctx)
	if err != nil {
		return nil
	}

	return &models.Order{
		ID:         orderID,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}
}
func (s *PostgresStore) GetOrdersByUserId(ctx context.Context, userId int) ([]*models.Order, error) {
	rows, err := s.conn.Query(ctx, `
SELECT
    o.id,
    o.user_id,
    o.total_price,
    o.status,
    oi.item_id,
    oi.quantity,
    oi.price
FROM orders o
JOIN order_items oi
ON o.id = oi.order_id
WHERE o.user_id = $1
`, userId)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}
	defer rows.Close()

	orderMap := make(map[int]*models.Order)
	for rows.Next() {
		var (
			orderID    int
			userID     int
			totalPrice int
			status     string
			itemID     *int
			quantity   *int
			price      *int
		)
		err := rows.Scan(
			&orderID,
			&userID,
			&totalPrice,
			&status,
			&itemID,
			&quantity,
			&price,
		)
		if err != nil {
			return nil, err
		}
		order, exists := orderMap[orderID]
		if !exists {
			order = &models.Order{
				ID:         orderID,
				UserID:     userID,
				TotalPrice: totalPrice,
				Status:     status,
				Items:      []models.LineItem{},
			}
			orderMap[orderID] = order

		}
		if itemID != nil {
			order.Items = append(order.Items, models.LineItem{
				ItemID:   *itemID,
				Quantity: *quantity,
				Price:    *price,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	orders := make([]*models.Order, 0, len(orderMap))
	for _, order := range orderMap {
		orders = append(orders, order)
	}

	return orders, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) {
	// TODO: implement
	userId := s.conn.QueryRow(ctx,
		`
INSERT INTO carts (id, user_id,activity)
    VALUES ($1, $2,$3)
RETURNING user_id
    `, cart.ID, cart.UserID, cart.Activity)
	var userID int
	err := userId.Scan(&userID)
	if err != nil {
		fmt.Printf("unable to scan row: %w", err)
	}
	for _, item := range cart.Items {
		_, err := s.conn.Exec(ctx,
			`
INSERT INTO cart_items (cart_id, item_id, quantity, price)
VALUES ($1, $2, $3,$4)
`, cart.ID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			fmt.Printf("unable to insert cart items: %w", err)
		}
	}

}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) *models.Cart {
	rows, err := s.conn.Query(ctx, `
SELECT
    c.id,
    c.user_id,
    c.activity,
    ci.item_id,
    ci.quantity,
    ci.price
FROM carts c
LEFT JOIN cart_items ci
ON c.id = ci.cart_id
WHERE c.user_id = $1
`, userID)
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer rows.Close()
	var cart *models.Cart

	for rows.Next() {
		var (
			itemID   *int
			quantity *int
			price    *int
		)

		if cart == nil {
			cart = &models.Cart{
				Items: []models.LineItem{},
			}
		}

		err := rows.Scan(
			&cart.ID,
			&cart.UserID,
			&cart.Activity,
			&itemID,
			&quantity,
			&price,
		)
		if err != nil {
			fmt.Println(err)
			return nil
		}

		if itemID != nil {
			cart.Items = append(cart.Items, models.LineItem{
				ItemID:   *itemID,
				Quantity: *quantity,
				Price:    *price,
			})
		}
	}

	if rows.Err() != nil {
		fmt.Println(rows.Err())
		return nil
	}

	return cart
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) {
	// TODO: implement
	_, err := s.conn.Exec(ctx,
		`DELETE FROM carts WHERE user_id = $1`, userID)
	if err != nil {
		fmt.Println(err)
	}
	_, err = s.conn.Exec(ctx, "DELETE FROM cart_items WHERE cart_id = $1", userID)
	if err != nil {
		fmt.Println(err)
	}
}

func (s *PostgresStore) UpdateQuantityItemFromUsersCart(ctx context.Context, userID int, itemId int, quantity int) bool {
	// TODO: implement
	row := s.conn.QueryRow(ctx, `
SELECT id FROM carts c WHERE user_id = $1

`, userID)
	var cartID string
	err := row.Scan(&cartID)
	if err != nil {
		fmt.Println(err)
		return false
	}
	_, err = s.conn.Exec(ctx, `
UPDATE cart_items
SET quantity = $1
WHERE cart_id = $2
  AND item_id = $3;
`, quantity, cartID, itemId)
	if err != nil {
		fmt.Println(err)
		return false
	}
	return true
}

//
//func (s *PostgresStore) RemoveCartItem(userID int, itemID int) bool {
//	// TODO: implement
//	return false
//}

// TODO: Task 7
// TODO: Method that updating item's stock
func (s *PostgresStore) IncreaseItemStock(ctx context.Context, itemId int, size int) {
	var itemStock int
	err2 := s.conn.QueryRow(ctx, `
SELECT stock FROM items WHERE id = $1
`, itemId).Scan(&itemStock)
	if err2 != nil {
		fmt.Println(err2)
		return
	}
	if size < itemStock {
		fmt.Printf("item stock is greater than size %d\n", size)
		return
	}
	_, err := s.conn.Exec(ctx,
		`
UPDATE items SET stock = $1 
WHERE id = $2
`, size, itemId)
	if err != nil {
		fmt.Println(err)
		return
	}
	_, err2 = s.conn.Exec(ctx, "Update items SET updated_at =$1 WHERE id = $2", time.Now(), itemId)

}

func (s *PostgresStore) NewUser(ctx context.Context, email, password string) (*models.User, error) {
	email = strings.ToLower(email)

	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	passwordHash := hashedBytes
	user := models.User{
		Email:        email,
		PasswordHash: passwordHash,
	}
	row := s.conn.QueryRow(ctx,
		`INSERT INTO users (email, password_hash) VALUES ($1, $2) RETURNING id`, email, passwordHash)
	err = row.Scan(&user.ID)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) Authenticate(ctx context.Context, email, password string) (*models.User, error) {
	email = strings.ToLower(email)
	user := models.User{
		Email: email,
	}
	err := s.conn.QueryRow(ctx,
		`SELECT id,password_hash FROM users WHERE email = $1`, email).Scan(&user.ID, &user.PasswordHash)
	if err != nil {
		return nil, err
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("password incorrect")
	}
	return &user, nil
}

func (s *PostgresStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user := models.User{}
	err := s.conn.QueryRow(ctx, `
SELECT u.* FROM users u
WHERE u.email = $1`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) AddRefreshToken(ctx context.Context, token string, userId int) {
	_, err := s.conn.Exec(ctx,
		`
INSERT INTO refresh_tokens (token_value, user_id)
VALUES ($1,$2)
`, token, userId)
	if err != nil {
		fmt.Println(err)
	}
}

func (s *PostgresStore) GetUserByRefreshToken(ctx context.Context, token string) (int, error) {
	row := s.conn.QueryRow(ctx,
		`
SELECT r.user_id FROM refresh_tokens r WHERE r.token_value = $1`, token)
	var userID int
	err := row.Scan(&userID)
	if err != nil {
		return 0, err
	}
	if userID == 0 {
		return 0, nil
	}
	return userID, nil

}

func (s *PostgresStore) RemoveRefreshToken(ctx context.Context, token string) {
	_, err := s.conn.Exec(ctx,
		`DELETE FROM refresh_tokens WHERE token_value = $1`, token)
	if err != nil {
		fmt.Println(err)
	}
}

func (s *PostgresStore) CreateIdempotencyRecord(ctx context.Context, idempotency_key string, order_id int) error {
	_, err := s.conn.Exec(ctx, `
INSERT INTO idempotency_records (idempotency_key, order_id)
VALUES ($1, $2)
`, idempotency_key, order_id)
	if err != nil {
		return err
	}
	return nil
}
