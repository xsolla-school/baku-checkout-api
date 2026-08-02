package store

import (
	"checkout-api/models"
	"context"
	"fmt"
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

func (s *PostgresStore) DeleteCart(userID int) {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) UpdateCartItems(userID int, itemID int, quantity int) (*models.Cart, error) {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) GetOrderByID(id int) *models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) GetUserOrders(userID int) []*models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) CancelOrder(orderId int) error {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) UpdateStock(id int, stock int) error {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) CheckIdempotencyKey(key string) *models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *PostgresStore) AddIdempotencyKey(key string, order *models.Order) {
	//TODO implement me
	panic("implement me")
}

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(id int) *models.Item {
	// TODO: query a single item with conn.QueryRow()
	return nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int) (*models.Order, error) {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()
	return nil, nil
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

func (s *PostgresStore) DeleteUserCart(userID int) {
	// TODO: implement
}

func (s *PostgresStore) UpdateCartItem(userID int, itemID int, quantity int) bool {
	// TODO: implement
	return false
}

func (s *PostgresStore) RemoveCartItem(userID int, itemID int) bool {
	// TODO: implement
	return false
}
