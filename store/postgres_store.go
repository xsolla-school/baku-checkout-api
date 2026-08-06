package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

type PostgresStore struct {
	conn *pgx.Conn
}

func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
	s := &PostgresStore{
		conn: conn,
	}
	return s
}

func (s *PostgresStore) GetItems(ctx context.Context, category, sort string) ([]*models.Item, error) {
	query := "SELECT id, name, category, description, price, stock FROM items WHERE 1=1"
	args := []any{}

	if category != "" {
		query += " AND category = $1"
		args = append(args, category)
	}
	if sort == "price" {
		query += " ORDER BY price"
	}

	rows, err := s.conn.Query(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query items: %w", err)
	}
	defer rows.Close()

	var items []*models.Item

	for rows.Next() {
		var item models.Item
		if err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Category,
			&item.Description,
			&item.Price,
			&item.Stock); err != nil {

			return nil, fmt.Errorf("scan item: %w", err)
		}
		items = append(items, &item)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *PostgresStore) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	query := "SELECT id, name, category, description, price, stock FROM items WHERE id = $1"

	row := s.conn.QueryRow(ctx, query, id)

	item := &models.Item{}

	if err := row.Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&item.Description,
		&item.Price,
		&item.Stock,
	); err != nil {
		return nil, fmt.Errorf("scan item by id: %w", err)
	}

	return item, nil
}

func (s *PostgresStore) CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error) {

	if _, err := s.GetUserCart(ctx, userID); err == nil {
		return nil, fmt.Errorf("user cart %d already exists", userID)
	}

	for _, item := range cartItems {
		itm, err := s.GetItemByID(ctx, item.ItemID)
		if err != nil {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}

		if itm.Stock < item.Quantity {
			return nil, fmt.Errorf("item %d has insufficient stock", item.ItemID)
		}
	}

	cart := &models.Cart{
		UserID:         userID,
		CartItems:      cartItems,
		LastActivityAt: time.Now(),
	}

	query := `
		INSERT INTO carts (user_id, last_activity_at)
		VALUES ($1, $2)
		RETURNING id
	`

	if err := s.conn.QueryRow(
		ctx,
		query,
		cart.UserID,
		cart.LastActivityAt,
	).Scan(&cart.ID); err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}

	query = `
		INSERT INTO cart_items (cart_id, item_id, quantity)
		VALUES ($1, $2, $3)
	`

	for _, item := range cart.CartItems {
		_, err := s.conn.Exec(
			ctx,
			query,
			cart.ID,
			item.ItemID,
			item.Quantity,
		)

		if err != nil {
			return nil, fmt.Errorf("insert cart item: %w", err)
		}
	}

	return cart, nil
}

func (s *PostgresStore) UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error) {

	cart, err := s.GetUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	if quantity <= 0 {
		deleteQuery := `DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`
		_, err := s.conn.Exec(ctx, deleteQuery, cart.ID, itemID)
		if err != nil {
			return nil, fmt.Errorf("delete cart item: %w", err)
		}
	} else {

		upsertQuery := `
            INSERT INTO cart_items (cart_id, item_id, quantity)
            VALUES ($1, $2, $3)
            ON CONFLICT (cart_id, item_id) 
            DO UPDATE SET quantity = EXCLUDED.quantity
        `
		_, err := s.conn.Exec(ctx, upsertQuery, cart.ID, itemID, quantity)
		if err != nil {
			return nil, fmt.Errorf("upsert cart item: %w", err)
		}
	}

	return s.GetCartItems(ctx, cart.ID)
}

func (s *PostgresStore) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {

	query := "SELECT id, user_id, total, status, created_at FROM orders WHERE id = $1"

	row := s.conn.QueryRow(ctx, query, id)

	var order models.Order

	err := row.Scan(
		&order.ID,
		&order.UserID,
		&order.Status,
		&order.TotalPrice,
		&order.Items)

	if err != nil {
		return nil, fmt.Errorf("scan order by id: %w", err)
	}

	return &order, nil
}

func (s *PostgresStore) GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error) {

	query := "SELECT id, user_id, total, status, created_at FROM orders where user_id = $1"

	rows, err := s.conn.Query(ctx, query, userID)

	if err != nil {
		return nil, fmt.Errorf("query user orders: %w", err)
	}

	defer rows.Close()

	var orders []*models.Order

	for rows.Next() {
		var order models.Order

		if err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan order by id: %w", err)
		}

		orders = append(orders, &order)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan user orders: %w", err)
	}

	for _, order := range orders {

		lineItems, err := s.getOrderItems(ctx, order.ID)

		if err != nil {
			return nil, fmt.Errorf("get order items: %w", err)
		}

		order.Items = lineItems
	}

	return orders, nil
}

func (s *PostgresStore) getOrderItems(ctx context.Context, orderID int) ([]models.LineItem, error) {

	query := "SELECT item_id, price, quantity from order_items where order_id = $1"

	rows, err := s.conn.Query(ctx, query, orderID)
	if err != nil {
		return nil, fmt.Errorf("query order items: %w", err)
	}
	defer rows.Close()

	var lineItems []models.LineItem

	for rows.Next() {

		var lineItem models.LineItem

		if err := rows.Scan(
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity); err != nil {
			return nil, fmt.Errorf("scan line item: %w", err)
		}

		lineItems = append(lineItems, lineItem)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("scan line items: %w", err)
	}
	return lineItems, nil
}

func (s *PostgresStore) CancelOrder(ctx context.Context, orderId int) error {

	query := "UPDATE orders SET status = 'cancelled' WHERE id = $1"

	orderItems, err := s.getOrderItems(ctx, orderId)

	if err != nil {
		return fmt.Errorf("get order by id: %w", err)
	}

	_, err = s.conn.Exec(ctx, query, orderId)

	if err != nil {
		return fmt.Errorf("update order: %w", err)
	}

	for _, orderItem := range orderItems {

		itm, err := s.GetItemByID(ctx, orderItem.ItemID)

		if err != nil {
			return fmt.Errorf("get item by id: %w", err)
		}

		err = s.UpdateStock(ctx, orderItem.ItemID, orderItem.Quantity+itm.Stock)

		if err != nil {
			return fmt.Errorf("update item: %w", err)
		}
	}

	return nil
}

func (s *PostgresStore) UpdateStock(ctx context.Context, id int, stock int) error {

	query := "UPDATE items SET stock = $1 WHERE id = $2"

	_, err := s.conn.Exec(ctx, query, stock, id)

	if err != nil {
		return fmt.Errorf("update stock: %w", err)
	}

	return nil
}

func (s *PostgresStore) CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error) {

	query := "SELECT status_code, body FROM idempotency_records WHERE key = $1 AND user_id = $2"

	var statusCode int
	var body []byte

	err := s.conn.QueryRow(ctx, query, key, userID).Scan(&statusCode, &body)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil, nil
		}
		return 0, nil, fmt.Errorf("check idempotency key: %w", err)
	}

	return statusCode, body, nil
}

func (s *PostgresStore) AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error {
	query := `
        INSERT INTO idempotency_records (user_id, key, status_code, body, created_at) 
        VALUES ($1, $2, $3, $4, $5)
        ON CONFLICT (user_id, key) DO NOTHING
    `

	_, err := s.conn.Exec(
		ctx,
		query,
		userID,
		key,
		statusCode,
		body,
		time.Now().UTC(),
	)
	if err != nil {
		return fmt.Errorf("insert idempotency record: %w", err)
	}

	return nil
}

func (s *PostgresStore) CreateOrderTx(ctx context.Context, order *models.Order) error {

	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin transaction: %w", err)
	}

	defer func() {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rolling back transaction: %v", err)
		}
	}()

	insertOrderQuery := "INSERT INTO ORDERS (user_id, total, status, created_at) VALUES ($1, $2, $3, $4) RETURNING id"
	insertOrderItemQuery := "INSERT INTO ORDER_ITEMS (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)"

	updateStockQuery := "UPDATE items SET stock = stock - $1 WHERE id = $2 AND stock >= $1"

	err = tx.QueryRow(
		ctx,
		insertOrderQuery,
		order.UserID,
		order.TotalPrice,
		order.Status,
		time.Now()).Scan(&order.ID)

	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}

	for _, orderItem := range order.Items {

		_, err := tx.Exec(
			ctx,
			insertOrderItemQuery,
			order.ID,
			orderItem.ItemID,
			orderItem.Price,
			orderItem.Quantity)

		if err != nil {
			return fmt.Errorf("insert order item: %w", err)
		}

		cmdTag, err := tx.Exec(ctx, updateStockQuery, orderItem.Quantity, orderItem.ItemID)
		if err != nil {
			return fmt.Errorf("update stock error: %w", err)
		}

		if cmdTag.RowsAffected() == 0 {
			return fmt.Errorf("insufficient stock for item_id: %d", orderItem.ItemID)
		}
	}

	return tx.Commit(ctx)
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {

	query := "SELECT id, user_id, last_activity_at FROM carts WHERE user_id = $1"

	row := s.conn.QueryRow(ctx, query, userID)

	cart := &models.Cart{}

	if err := row.Scan(
		&cart.ID,
		&cart.UserID,
		&cart.LastActivityAt,
	); err != nil {
		return nil, err
	}

	cartItems, err := s.GetCartItems(ctx, cart.ID)

	if err != nil {
		return nil, err
	}

	cart.CartItems = cartItems

	return cart, nil
}

func (s *PostgresStore) GetCartItems(ctx context.Context, cartID int) ([]models.CartItem, error) {
	query := `
		SELECT item_id, quantity
		FROM cart_items
		WHERE cart_id = $1
	`

	rows, err := s.conn.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("query cart items: %w", err)
	}
	defer rows.Close()

	var items []models.CartItem

	for rows.Next() {
		var item models.CartItem

		if err := rows.Scan(
			&item.ItemID,
			&item.Quantity,
		); err != nil {
			return nil, fmt.Errorf("scan cart item: %w", err)
		}

		items = append(items, item)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return items, nil
}

func (s *PostgresStore) DeleteCart(ctx context.Context, userID int) error {

	query := "DELETE FROM carts WHERE user_id = $1"

	if _, err := s.conn.Exec(ctx, query, userID); err != nil {
		return fmt.Errorf("delete user cart: %w", err)
	}

	return nil
}
