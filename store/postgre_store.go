package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// PostgresStore backs the ItemStore interface with Postgres.
type PostgresStore struct {
	conn *pgx.Conn
}

// NewPostgresStore wires up a store around an already-connected *pgx.Conn.
// See main.go for how the connection itself gets created (homework #5).
func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
	return &PostgresStore{conn: conn}
}

//items

func (s *PostgresStore) GetItems() []*models.Item {
	ctx := context.Background()
	rows, err := s.conn.Query(ctx, `
		SELECT id, name, description, price, stock_size, category, created_at
		FROM items
		ORDER BY id`)
	if err != nil {
		log.Printf("GetItems: query failed: %v", err)
		return nil
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.Price,
			&item.StockSize, &item.Category, &item.CreatedAt,
		); err != nil {
			log.Printf("GetItems: scan failed: %v", err)
			return nil
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		log.Printf("GetItems: rows error: %v", rows.Err())
		return nil
	}
	return items
}

func (s *PostgresStore) GetItemById(id int) *models.Item {
	ctx := context.Background()
	var item models.Item
	err := s.conn.QueryRow(ctx, `
		SELECT id, name, description, price, stock_size, category, created_at
		FROM items WHERE id = $1`, id,
	).Scan(&item.ID, &item.Name, &item.Description, &item.Price,
		&item.StockSize, &item.Category, &item.CreatedAt)

	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("GetItemById(%d): %v", id, err)
		}
		return nil
	}
	return &item
}

func (s *PostgresStore) GetItemsByCategory(category string) []*models.Item {
	ctx := context.Background()
	rows, err := s.conn.Query(ctx, `
		SELECT id, name, description, price, stock_size, category, created_at
		FROM items WHERE category = $1
		ORDER BY id`, category)
	if err != nil {
		log.Printf("GetItemsByCategory(%s): %v", category, err)
		return nil
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(
			&item.ID, &item.Name, &item.Description, &item.Price,
			&item.StockSize, &item.Category, &item.CreatedAt,
		); err != nil {
			log.Printf("GetItemsByCategory: scan failed: %v", err)
			return nil
		}
		items = append(items, &item)
	}
	return items
}

//TODO:Create item and IncreaseItemQuantity funcs

// orders
func (s *PostgresStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	ctx := context.Background()

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		log.Printf("CreateOrder: begin tx: %v", err)
		return nil
	}
	defer tx.Rollback(ctx) // no-op once committed

	for _, li := range items {
		var stock int
		err := tx.QueryRow(ctx,
			`SELECT stock_size FROM items WHERE id = $1 FOR UPDATE`,
			li.ItemID,
		).Scan(&stock)
		if err != nil {
			log.Printf("CreateOrder: lock item %d: %v", li.ItemID, err)
			return nil
		}
		if stock < li.Quantity {
			log.Printf("CreateOrder: insufficient stock for item %d (have %d, need %d)",
				li.ItemID, stock, li.Quantity)
			return nil
		}
	}

	var order models.Order
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, total, status)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, total, status, created_at`,
		userID, total, status,
	).Scan(&order.ID, &order.UserID, &order.TotalPrice, &order.Status, &order.CreatedAt)
	if err != nil {
		log.Printf("CreateOrder: insert order: %v", err)
		return nil
	}

	for _, li := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, item_id, price, quantity)
			VALUES ($1, $2, $3, $4)`,
			order.ID, li.ItemID, li.Price, li.Quantity,
		); err != nil {
			log.Printf("CreateOrder: insert order_item: %v", err)
			return nil
		}

		if _, err := tx.Exec(ctx, `
			UPDATE items SET stock_size = stock_size - $1 WHERE id = $2`,
			li.Quantity, li.ItemID,
		); err != nil {
			log.Printf("CreateOrder: decrement stock: %v", err)
			return nil
		}
	}

	if err := tx.Commit(ctx); err != nil {
		log.Printf("CreateOrder: commit: %v", err)
		return nil
	}

	order.Items = items
	return &order
}

func (s *PostgresStore) GetOrdersByUserId(id int) []*models.Order {
	ctx := context.Background()

	rows, err := s.conn.Query(ctx, `
		SELECT id, user_id, total, status, created_at
		FROM orders WHERE user_id = $1
		ORDER BY created_at DESC`, id)
	if err != nil {
		log.Printf("GetOrdersByUserId(%d): %v", id, err)
		return nil
	}

	var orders []*models.Order
	orderIdx := make(map[int]*models.Order)
	for rows.Next() {
		var o models.Order
		if err := rows.Scan(&o.ID, &o.UserID, &o.TotalPrice, &o.Status, &o.CreatedAt); err != nil {
			rows.Close()
			log.Printf("GetOrdersByUserId: scan order: %v", err)
			return nil
		}
		orders = append(orders, &o)
		orderIdx[o.ID] = &o
	}
	rows.Close()

	if len(orders) == 0 {
		return orders
	}

	orderIDs := make([]int, 0, len(orders))
	for _, o := range orders {
		orderIDs = append(orderIDs, o.ID)
	}

	itemRows, err := s.conn.Query(ctx, `
		SELECT order_id, item_id, price, quantity
		FROM order_items
		WHERE order_id = ANY($1)`, orderIDs)
	if err != nil {
		log.Printf("GetOrdersByUserId: query order_items: %v", err)
		return orders
	}
	defer itemRows.Close()

	for itemRows.Next() {
		var orderID int
		var li models.LineItem
		if err := itemRows.Scan(&orderID, &li.ItemID, &li.Price, &li.Quantity); err != nil {
			log.Printf("GetOrdersByUserId: scan order_item: %v", err)
			continue
		}
		if o, ok := orderIdx[orderID]; ok {
			o.Items = append(o.Items, li)
		}
	}

	return orders
}

// carts
func (s *PostgresStore) CreateUserCart(cart *models.Cart) {
	ctx := context.Background()
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		log.Printf("CreateUserCart: begin tx: %v", err)
		return
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, `
		INSERT INTO carts (user_id, last_activity_at)
		VALUES ($1, $2) RETURNING id`,
		cart.UserID, cart.LastActivityAt,
	).Scan(&cart.ID)
	if err != nil {
		log.Printf("CreateUserCart: insert cart: %v", err)
		return
	}

	for _, li := range cart.Items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO cart_items (cart_id, item_id, quantity)
			VALUES ($1, $2, $3)`,
			cart.ID, li.ItemID, li.Quantity,
		); err != nil {
			log.Printf("CreateUserCart: insert cart_item: %v", err)
			return
		}
	}
	if err := tx.Commit(ctx); err != nil {
		log.Printf("CreateUserCart: commit: %v", err)
	}
}

func (s *PostgresStore) GetUserCart(userID int) *models.Cart {
	ctx := context.Background()
	var cart models.Cart
	err := s.conn.QueryRow(ctx, `
		SELECT id, user_id, last_activity_at FROM carts WHERE user_id = $1`, userID,
	).Scan(&cart.ID, &cart.UserID, &cart.LastActivityAt)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("GetUserCart(%d): %v", userID, err)
		}
		return nil
	}

	rows, err := s.conn.Query(ctx, `
		SELECT ci.item_id, ci.quantity, i.price
		FROM cart_items ci JOIN items i ON i.id = ci.item_id
		WHERE ci.cart_id = $1`, cart.ID)
	if err != nil {
		log.Printf("GetUserCart: query items: %v", err)
		return &cart
	}
	defer rows.Close()
	for rows.Next() {
		var li models.LineItem
		if err := rows.Scan(&li.ItemID, &li.Quantity, &li.Price); err == nil {
			cart.Items = append(cart.Items, li)
		}
	}
	return &cart
}

func (s *PostgresStore) UpdateCartItemQuantity(userID, itemID, quantity int) *models.Cart {
	ctx := context.Background()
	cart := s.GetUserCart(userID)
	if cart == nil {
		return nil
	}
	tag, err := s.conn.Exec(ctx, `
		UPDATE cart_items SET quantity = $1 WHERE cart_id = $2 AND item_id = $3`,
		quantity, cart.ID, itemID)
	if err != nil || tag.RowsAffected() == 0 {
		log.Printf("UpdateCartItemQuantity: %v", err)
		return nil
	}
	s.conn.Exec(ctx, `UPDATE carts SET last_activity_at = $1 WHERE id = $2`, time.Now(), cart.ID)
	return s.GetUserCart(userID)
}

func (s *PostgresStore) RemoveCartItem(userID, itemID int) *models.Cart {
	ctx := context.Background()
	cart := s.GetUserCart(userID)
	if cart == nil {
		return nil
	}
	if _, err := s.conn.Exec(ctx, `
		DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`, cart.ID, itemID); err != nil {
		log.Printf("RemoveCartItem: %v", err)
		return nil
	}
	s.conn.Exec(ctx, `UPDATE carts SET last_activity_at = $1 WHERE id = $2`, time.Now(), cart.ID)
	return s.GetUserCart(userID)
}

func (s *PostgresStore) DeleteUserCart(userID int) {
	ctx := context.Background()
	// cart_items rows vanish automatically via ON DELETE CASCADE
	if _, err := s.conn.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		log.Printf("DeleteUserCart(%d): %v", userID, err)
	}
}

//idempotency

func (s *PostgresStore) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
	ctx := context.Background()
	var rec models.IdempotencyRecord
	err := s.conn.QueryRow(ctx, `
		SELECT key, status_code, body, body_hash, expires_at
		FROM idempotency_keys WHERE key = $1`, key,
	).Scan(&rec.Key, &rec.StatusCode, &rec.Body, &rec.BodyHash, &rec.ExpiresAt)

	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("GetIdempotencyRecord: %v", err)
		}
		return nil
	}
	return &rec
}

func (s *PostgresStore) SaveIdempotencyRecord(rec *models.IdempotencyRecord) {
	ctx := context.Background()
	_, err := s.conn.Exec(ctx, `
		INSERT INTO idempotency_keys (key, status_code, body, body_hash, expires_at)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (key) DO UPDATE
		SET status_code = EXCLUDED.status_code,
		    body        = EXCLUDED.body,
		    body_hash   = EXCLUDED.body_hash,
		    expires_at  = EXCLUDED.expires_at`,
		rec.Key, rec.StatusCode, rec.Body, rec.BodyHash, rec.ExpiresAt,
	)
	if err != nil {
		log.Printf("SaveIdempotencyRecord: %v", err)
	}
}

//users

func (s *PostgresStore) GetUserByUsername(username string) *models.User {
	ctx := context.Background()
	var u models.User
	err := s.conn.QueryRow(ctx, `
		SELECT id, username, password, first_name, last_name, created_at
		FROM users WHERE username = $1`, username,
	).Scan(&u.ID, &u.Username, &u.Password, &u.FirstName, &u.LastName, &u.CreatedAt)

	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("GetUserByUsername(%s): %v", username, err)
		}
		return nil
	}
	return &u
}

func (s *PostgresStore) CreateUser(username, hashedPassword, firstName, lastName string) *models.User {
	ctx := context.Background()
	var u models.User
	err := s.conn.QueryRow(ctx, `
		INSERT INTO users (username, password, first_name, last_name)
		VALUES ($1, $2, $3, $4)
		RETURNING id, username, password, first_name, last_name, created_at`,
		username, hashedPassword, firstName, lastName,
	).Scan(&u.ID, &u.Username, &u.Password, &u.FirstName, &u.LastName, &u.CreatedAt)
	if err != nil {
		log.Printf("CreateUser: %v", err)
		return nil
	}
	return &u
}

//token

func (s *PostgresStore) SaveRefreshToken(rt *models.RefreshToken) error {
	ctx := context.Background()
	_, err := s.conn.Exec(ctx, `
		INSERT INTO refresh_tokens (user_id, token, expires_at)
		VALUES ($1, $2, $3)`,
		rt.UserID, rt.Token, rt.ExpiresAt,
	)
	return err
}

func (s *PostgresStore) GetRefreshToken(token string) *models.RefreshToken {
	ctx := context.Background()
	var rt models.RefreshToken
	err := s.conn.QueryRow(ctx, `
		SELECT id, user_id, token, active, expires_at, created_at
		FROM refresh_tokens WHERE token = $1`, token,
	).Scan(&rt.ID, &rt.UserID, &rt.Token, &rt.Active, &rt.ExpiresAt, &rt.CreatedAt)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			log.Printf("GetRefreshToken: %v", err)
		}
		return nil
	}
	return &rt
}

func (s *PostgresStore) DeactivateRefreshToken(token string) error {
	ctx := context.Background()
	_, err := s.conn.Exec(ctx, `UPDATE refresh_tokens SET active = FALSE WHERE token = $1`, token)
	return err
}
