package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"checkout-api/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	idempotencyTTL = 24 * time.Hour
	cartTTL        = 30 * time.Minute
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) GetItems(ctx context.Context) ([]*models.Item, error) {
	query := `
		SELECT id, name, description, price, stock, created_at 
		FROM items`

	rows, err := s.pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Description,
			&item.Price,
			&item.Stock,
			&item.CreatedAt)

		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan item row", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read item rows", rows.Err())
	}

	return items, nil
}

func (s *Store) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	query := `
		SELECT id, name, description, price, stock, created_at
		FROM items
		WHERE id = $1
	`

	var item models.Item
	err := s.pool.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.Stock,
		&item.CreatedAt)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to scan item row", err)
	}

	return &item, nil
}

func (s *Store) CreateOrder(ctx context.Context, userID int, items []models.LineItem, totalPrice int, status string) (*models.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to begin transaction", err)
	}
	defer tx.Rollback(ctx)

	orderQuery := `
		INSERT INTO orders (user_id, total_price, status)
		VALUES ($1, $2, $3)
		RETURNING id, created_at
	`

	order := models.Order{
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     status,
	}

	err = tx.QueryRow(ctx, orderQuery, userID, totalPrice, status).
		Scan(&order.ID,
			&order.CreatedAt)

	if err != nil {
		return nil, fmt.Errorf("%w: failed to insert order", err)
	}

	lineQuery := `
		INSERT INTO order_items (order_id, item_id, price, quantity)
		SELECT $1, id, price, $3
		FROM items
		WHERE id = $2
		RETURNING item_id, price, quantity
	`

	order.Items = make([]models.LineItem, 0, len(items))
	for _, item := range items {
		var lineItem models.LineItem
		err := tx.QueryRow(ctx, lineQuery, order.ID, item.ItemID, item.Quantity).
			Scan(&lineItem.ItemID,
				&lineItem.Price,
				&lineItem.Quantity)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: failed to insert order item %d", err, item.ItemID)
		}

		order.Items = append(order.Items, lineItem)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%w: failed to commit order", err)
	}

	return &order, nil
}

func (s *Store) GetOrderHistory(ctx context.Context, userID int) ([]*models.Order, error) {

	query := `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
	`

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetOrderHistory", err)
	}
	defer rows.Close()

	orders := make([]*models.Order, 0)
	ordersByID := make(map[int]*models.Order)
	for rows.Next() {
		var order models.Order
		err := rows.Scan(
			&order.ID,
			&order.UserID,
			&order.TotalPrice,
			&order.Status,
			&order.CreatedAt)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan order row", err)
		}
		order.Items = make([]models.LineItem, 0)
		orders = append(orders, &order)
		ordersByID[order.ID] = &order
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read order rows", rows.Err())
	}

	if len(orders) == 0 {
		return orders, nil
	}

	orderIDs := make([]int, 0, len(orders))
	for _, order := range orders {
		orderIDs = append(orderIDs, order.ID)
	}

	lineQuery := `
		SELECT order_id, item_id, price, quantity
		FROM order_items
		WHERE order_id = ANY($1)
	`

	lineRows, err := s.pool.Query(ctx, lineQuery, orderIDs)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on order items", err)
	}
	defer lineRows.Close()

	for lineRows.Next() {
		var orderID int
		var lineItem models.LineItem
		err := lineRows.Scan(
			&orderID,
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan order item row", err)
		}
		if order, ok := ordersByID[orderID]; ok {
			order.Items = append(order.Items, lineItem)
		}
	}
	if lineRows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read order item rows", lineRows.Err())
	}

	return orders, nil
}

func (s *Store) CreateCart(ctx context.Context, cart *models.Cart) (*models.Cart, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to begin transaction", err)
	}
	defer tx.Rollback(ctx)

	cartQuery := `
		INSERT INTO carts (user_id)
		VALUES ($1)
		ON CONFLICT (user_id) DO UPDATE
		SET last_activity = NOW()
		WHERE carts.last_activity <= NOW() - make_interval(secs => $2)
		RETURNING id, last_activity
	`

	err = tx.QueryRow(ctx, cartQuery, cart.UserID, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart already exists")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to create cart", err)
	}

	if _, err := tx.Exec(ctx, `DELETE FROM cart_items WHERE cart_id = $1`, cart.ID); err != nil {
		return nil, fmt.Errorf("%w: failed to clear cart", err)
	}

	lineQuery := `
		INSERT INTO cart_items (cart_id, item_id, price, quantity)
		SELECT $1, id, price, $3
		FROM items
		WHERE id = $2
		RETURNING price
	`

	for i := range cart.Items {
		err := tx.QueryRow(ctx, lineQuery, cart.ID, cart.Items[i].ItemID, cart.Items[i].Quantity).
			Scan(&cart.Items[i].Price)

		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("item %d not found", cart.Items[i].ItemID)
		}
		if err != nil {
			return nil, fmt.Errorf("%w: failed to add item %d to cart", err, cart.Items[i].ItemID)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("%w: failed to commit cart", err)
	}

	return cart, nil
}

func (s *Store) GetCart(ctx context.Context, userID int) (*models.Cart, error) {
	query := `
		UPDATE carts
		SET last_activity = NOW()
		WHERE user_id = $1
		  AND last_activity > NOW() - make_interval(secs => $2)
		RETURNING id, user_id, last_activity
	`

	var cart models.Cart
	err := s.pool.QueryRow(ctx, query, userID, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.UserID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to load cart", err)
	}

	cart.Items, err = s.cartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	return &cart, nil
}

func (s *Store) UpdateCartItem(ctx context.Context, userID, itemID, quantity int) (*models.Cart, error) {
	query := `
              WITH active_cart AS (
                      UPDATE carts
                      SET last_activity = NOW()
                      WHERE user_id = $1
                        AND last_activity > NOW() - make_interval(secs => $4)
                      RETURNING id, user_id, last_activity
              )
              UPDATE cart_items ci
              SET quantity = $3
              FROM active_cart ac
              WHERE ci.cart_id = ac.id
                AND ci.item_id = $2
              RETURNING ac.id, ac.user_id, ac.last_activity
      `

	var cart models.Cart
	err := s.pool.QueryRow(ctx, query, userID, itemID, quantity, cartTTL.Seconds()).
		Scan(&cart.ID,
			&cart.UserID,
			&cart.LastActivity)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, errors.New("cart or item not found")
	}
	if err != nil {
		return nil, fmt.Errorf("%w: failed to update cart item", err)
	}

	cart.Items, err = s.cartItems(ctx, cart.ID)
	if err != nil {
		return nil, err
	}

	return &cart, nil
}

func (s *Store) DeleteCartItem(ctx context.Context, userID, itemID int) error {
	query := `
		WITH active AS (
			UPDATE carts
			SET last_activity = NOW()
			WHERE user_id = $1
			  AND last_activity > NOW() - make_interval(secs => $3)
			RETURNING id
		)
		DELETE FROM cart_items ci
		USING active a
		WHERE ci.cart_id = a.id
		  AND ci.item_id = $2
		RETURNING ci.cart_id
	`

	var cartID int
	err := s.pool.QueryRow(ctx, query, userID, itemID, cartTTL.Seconds()).Scan(&cartID)

	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("cart or item not found")
	}
	if err != nil {
		return fmt.Errorf("%w: failed to delete cart item", err)
	}

	emptyQuery := `
		DELETE FROM carts c
		WHERE c.id = $1
		  AND NOT EXISTS (SELECT 1 FROM cart_items ci WHERE ci.cart_id = c.id)
	`

	if _, err := s.pool.Exec(ctx, emptyQuery, cartID); err != nil {
		return fmt.Errorf("%w: failed to delete empty cart", err)
	}

	return nil
}

func (s *Store) DeleteCart(ctx context.Context, userID int) error {
	if _, err := s.pool.Exec(ctx, `DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return fmt.Errorf("%w: failed to delete cart", err)
	}

	return nil
}

func (s *Store) cartItems(ctx context.Context, cartID int) ([]models.LineItem, error) {
	query := `
		SELECT item_id, price, quantity
		FROM cart_items
		WHERE cart_id = $1
	`

	rows, err := s.pool.Query(ctx, query, cartID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on cart items", err)
	}
	defer rows.Close()

	items := make([]models.LineItem, 0)
	for rows.Next() {
		var lineItem models.LineItem
		err := rows.Scan(
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf("%w: unable to scan cart item row", err)
		}
		items = append(items, lineItem)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("%w: failed to read cart item rows", rows.Err())
	}

	return items, nil
}

func (s *Store) GetIdempotentOrder(ctx context.Context, userID int, key string) (*models.Order, bool, error) {
	keyQuery := `
		SELECT order_id
		FROM idempotency_keys
		WHERE user_id = $1
		  AND key = $2
		  AND created_at > NOW() - make_interval(secs => $3)
	`

	var orderID *int
	err := s.pool.QueryRow(ctx, keyQuery, userID, key, idempotencyTTL.Seconds()).Scan(&orderID)

	if errors.Is(err, pgx.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("%w: failed to load idempotency key", err)
	}

	if orderID == nil {
		return nil, true, nil
	}

	orderQuery := `
		SELECT id, user_id, total_price, status, created_at
		FROM orders
		WHERE id = $1
	`

	var order models.Order
	err = s.pool.QueryRow(ctx, orderQuery, *orderID).Scan(
		&order.ID,
		&order.UserID,
		&order.TotalPrice,
		&order.Status,
		&order.CreatedAt)

	if err != nil {
		return nil, false, fmt.Errorf("%w: failed to load idempotent order", err)
	}

	return &order, true, nil
}

func (s *Store) SaveIdempotentOrder(ctx context.Context, userID int, key string, order *models.Order) error {
	query := `
		INSERT INTO idempotency_keys (user_id, key, order_id, status)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (user_id, key) DO NOTHING
	`

	var orderID *int
	status := "failed"
	if order != nil {
		orderID = &order.ID
		status = "succeeded"
	}

	if _, err := s.pool.Exec(ctx, query, userID, key, orderID, status); err != nil {
		return fmt.Errorf("%w: failed to save idempotency key", err)
	}

	return nil
}

func (s *Store) SignUp(ctx context.Context, username string, password string) error {
	query := `
		INSERT INTO users (username, password)
		VALUES ($1, $2)
	`

	if _, err := s.pool.Exec(ctx, query, username, password); err != nil {
		return fmt.Errorf("%w: failed to insert user", err)
	}

	return nil
}
