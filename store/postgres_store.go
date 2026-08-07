package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
)

var ErrOutOfStock = errors.New("out of stock")

type PostgresStore struct {
	conn *pgx.Conn
}

// NewPostgresStore creates a Store preloaded with seed data.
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
			// Handle the scan error, potentially breaking the loop or logging and continuing
			fmt.Printf("unable to scan row: %v", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate items: %w", err)
	}

	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	// TODO: query a single item with conn.QueryRow()
	row := s.conn.QueryRow(ctx, "SELECT * FROM items where id=$1", id)

	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("%w: unable to scan row", err)
	}

	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: unable to start transaction", err)
	}
	defer tx.Rollback(ctx)

	for _, item := range items {
		var remainingStock int
		err = tx.QueryRow(ctx, "UPDATE items SET stock - $1 WHERE id = $2 AND stock >= $1 RETURNING stock", item.Quantity, item.ItemID).Scan(&remainingStock)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("%w: item %d", ErrOutOfStock, item.ItemID)
		}

		if err != nil {
			return nil, fmt.Errorf("decrement stock for item %d: %w", item.ItemID, err)
		}
	}

	order := &models.Order{
		UserId: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	err = tx.QueryRow(ctx, "INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id", userID, total, status).Scan(&order.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: unable to insert order", err)
	}

	for _, item := range items {
		_, err = tx.Exec(ctx, "INSERT INTO order_items (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)", order.ID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to insert order item", err)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit order transaction: %w", err)
	}

	return order, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, userID int, req *models.CreateCartRequest) (*models.Cart, error) {
	// TODO: implement
	if req == nil {
		return nil, fmt.Errorf("cart cannot be nil")
	}

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin cart transaction: %w", err)
	}

	defer tx.Rollback(ctx)

	_, err = tx.Exec(
		ctx,
		`DELETE FROM cart WHERE user_id = $1 AND expires_at <= NOW()`,
		userID,
	)
	if err != nil {
		return nil, fmt.Errorf("delete expired cart: %w", err)
	}

	cart := &models.Cart{
		UserId:    userID,
		LineItems: req.Items,
	}

	err = tx.QueryRow(ctx, "INSERT INTO cart (user_id, expires_at) VALUES ($1, NOW() + INTERVAL '30 minutes') RETURNING id, expires_at", cart.UserId).Scan(&cart.ID, &cart.ExpiresAt)
	if err != nil {
		return nil, fmt.Errorf("insert cart: %w", err)
	}

	for _, item := range cart.LineItems {
		_, err = tx.Exec(ctx, "INSERT INTO cart_items (cart_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)", cart.ID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf(
				"insert item %d into cart: %w",
				item.ItemID,
				err,
			)
		}
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit cart transaction: %w", err)
	}

	return cart, nil
}

func (s *PostgresStore) UserOrderHistory(ctx context.Context, userID int) ([]*models.Order, error) {
	rows, err := s.conn.Query(ctx, "SELECT id, user_id, total, status FROM orders WHERE user_id = $1 ORDER BY created_at DESC", userID)
	if err != nil {
		return nil, fmt.Errorf("get user orders: %w", err)
	}
	defer rows.Close()

	orders := make([]*models.Order, 0)
	for rows.Next() {
		var order models.Order
		if err := rows.Scan(&order.ID, &order.UserId, &order.Total, &order.Status); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		orders = append(orders, &order)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate orders: %w", err)
	}

	for _, order := range orders {
		itemRows, err := s.conn.Query(ctx, "SELECT item_id, quantity, price FROM order_items WHERE order_id = $1", order.ID)
		if err != nil {
			return nil, fmt.Errorf("get order items: %w", err)
		}
		for itemRows.Next() {
			var item models.LineItem
			if err := itemRows.Scan(&item.ItemID, &item.Quantity, &item.Price); err != nil {
				itemRows.Close()
				return nil, fmt.Errorf("scan order item: %w", err)
			}
			order.Items = append(order.Items, item)
		}
		if err := itemRows.Err(); err != nil {
			itemRows.Close()
			return nil, fmt.Errorf("iterate order items: %w", err)
		}
		itemRows.Close()
	}
	return orders, nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	// TODO: implement
	var cart models.Cart
	err := s.conn.QueryRow(ctx, "SELECT id, user_id, expires_at FROM cart WHERE user_id=$1 AND expires_at > NOW()", userID).Scan(&cart.ID, &cart.UserId, &cart.ExpiresAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}

	if err != nil {
		return nil, fmt.Errorf("%w: unable to scan row", err)
	}

	rows, err := s.conn.Query(ctx, "SELECT item_id, price, quantity FROM cart_items WHERE cart_id=$1", cart.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: unable to scan row", err)
	}
	defer rows.Close()

	cart.LineItems = make([]models.LineItem, 0)

	for rows.Next() {
		var item models.LineItem

		err = rows.Scan(
			&item.ItemID,
			&item.Price,
			&item.Quantity,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan row", err)
		}
		cart.LineItems = append(cart.LineItems, item)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: unable to scan row", err)
	}

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	// TODO: implement
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: unable to start transaction", err)
	}

	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "DELETE FROM cart_items WHERE cart_id IN (SELECT id FROM cart WHERE user_id=$1)", userID)
	if err != nil {
		return fmt.Errorf("%w: unable to delete user cart", err)
	}

	result, err := tx.Exec(ctx, "DELETE FROM cart WHERE user_id=$1", userID)
	if err != nil {
		return fmt.Errorf("%w: unable to delete user cart", err)
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("%w: user cart doesnt exist", errors.New("user cart doesnt exist"))
	}

	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit cart deletion: %w", err)
	}

	return nil
}

func (s *PostgresStore) UpdateItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, bool, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin cart update transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var cart models.Cart

	err = tx.QueryRow(ctx, `SELECT id, user_id, expires_at FROM cart WHERE user_id = $1 AND expires_at > NOW()`, userID).Scan(&cart.ID, &cart.UserId, &cart.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get user cart: %w", err)
	}

	result, err := tx.Exec(ctx, `UPDATE cart_items SET quantity = $1 WHERE cart_id = $2 AND item_id = $3`, quantity, cart.ID, itemID)
	if err != nil {
		return nil, false, fmt.Errorf("update cart item: %w", err)
	}

	updated := result.RowsAffected() > 0

	rows, err := tx.Query(ctx, `SELECT item_id, price, quantity FROM cart_items WHERE cart_id = $1`, cart.ID)
	if err != nil {
		return nil, false, fmt.Errorf("get updated cart items: %w", err)
	}
	defer rows.Close()

	cart.LineItems = make([]models.LineItem, 0)

	for rows.Next() {
		var item models.LineItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Price,
			&item.Quantity,
		); err != nil {
			return nil, false, fmt.Errorf("scan cart item: %w", err)
		}
		cart.LineItems = append(cart.LineItems, item)
	}

	if err := rows.Err(); err != nil {
		return nil, false, fmt.Errorf("iterate cart items: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit cart update: %w", err)
	}
	return &cart, updated, nil
}

func (s *PostgresStore) DeleteItemFromCart(ctx context.Context, userID int, itemID int) (*models.Cart, bool, error) {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("begin cart deletion transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	var cart models.Cart

	err = tx.QueryRow(ctx, `SELECT id, user_id, expires_at FROM cart WHERE user_id = $1 AND expires_at > NOW()`, userID).Scan(&cart.ID, &cart.UserId, &cart.ExpiresAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get user cart: %w", err)
	}

	result, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`, cart.ID, itemID)
	if err != nil {
		return nil, false, fmt.Errorf("delete cart item: %w", err)
	}

	deleted := result.RowsAffected() > 0

	rows, err := tx.Query(ctx, `SELECT item_id, price, quantity FROM cart_items WHERE cart_id = $1`, cart.ID)
	if err != nil {
		return nil, false, fmt.Errorf("get remaining cart items: %w", err)
	}

	cart.LineItems = make([]models.LineItem, 0)

	for rows.Next() {
		var item models.LineItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Price,
			&item.Quantity,
		); err != nil {
			rows.Close()
			return nil, false, fmt.Errorf("scan cart item: %w", err)
		}

		cart.LineItems = append(cart.LineItems, item)
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, false, fmt.Errorf("iterate cart items: %w", err)
	}

	rows.Close()

	if err := tx.Commit(ctx); err != nil {
		return nil, false, fmt.Errorf("commit cart deletion: %w", err)
	}

	return &cart, deleted, nil
}

func (s *PostgresStore) IKeyExists(ctx context.Context, idempotentKey string, requestHash string, request *models.PaymentRequest) (*models.PaymentResponse, bool, bool, error) {
	if request == nil {
		return nil, false, false, errors.New("request is nil")
	}

	_, err := s.conn.Exec(ctx, `DELETE FROM idempotency_keys WHERE key = $1 AND expires_at <= NOW()`, idempotentKey)
	if err != nil {
		return nil, false, false, fmt.Errorf("delete expired key: %w", err)
	}
	result, err := s.conn.Exec(
		ctx,
		`INSERT INTO idempotency_keys (key, request_hash, payment_id, user_id, status, expires_at) VALUES ($1, $2, 0, $3, 'PENDING', NOW() + INTERVAL '24 hours') ON CONFLICT (key) DO NOTHING`,
		idempotentKey, requestHash, request.UserId)
	if err != nil {
		return nil, false, false, fmt.Errorf("reserve key: %w", err)
	}

	if result.RowsAffected() == 1 {
		return &models.PaymentResponse{
			PaymentId:    0,
			UserId:       request.UserId,
			Status:       "PENDING",
			RequiresHash: requestHash,
		}, false, false, nil
	}

	response := &models.PaymentResponse{}

	err = s.conn.QueryRow(ctx, "SELECT payment_id, user_id, status, expires_at, request_hash FROM idempotency_keys WHERE key = $1", idempotentKey).Scan(&response.PaymentId, &response.UserId, &response.Status, &response.ExpiresAt, &response.RequiresHash)

	if err != nil {
		return nil, false, false, fmt.Errorf("get idempotency response: %w", err)
	}

	if response.RequiresHash != requestHash {
		return response, true, true, nil
	}

	return response, true, false, nil
}

func (s *PostgresStore) CompleteIdempotencyKey(ctx context.Context, key string) (*models.PaymentResponse, error) {
	response := &models.PaymentResponse{}

	err := s.conn.QueryRow(
		ctx,
		`UPDATE idempotency_keys SET status = 'SUCCESSFUL' WHERE key = $1 RETURNING payment_id, user_id, status, expires_at, request_hash`, key).Scan(&response.PaymentId, &response.UserId, &response.Status, &response.ExpiresAt, &response.RequiresHash)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("idempotency key does not exist")
	}

	if err != nil {
		return nil, fmt.Errorf(
			"complete idempotency key: %w",
			err,
		)
	}

	return response, nil
}

func (s *PostgresStore) DeleteKey(ctx context.Context, idempotentKey string) error {
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("%w: unable to start transaction", err)
	}
	defer tx.Rollback(ctx)

	_, err = tx.Exec(ctx, "DELETE FROM idempotency_keys WHERE key = $1", idempotentKey)
	if err != nil {
		return fmt.Errorf("%w: unable to delete idempotency_key", err)
	}
	if err = tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}
