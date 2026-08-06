package postgres

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"
	
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var(
	ErrPaymentFailed = errors.New("payment processing failed")
)
type OrderRepository struct {
	db *pgxpool.Pool
}

func NewOrderRepository(db *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{db: db}
}

type OrderLineItem struct {
	ItemID   string
	Name     string
	Price    float64
	Stock    int
	Quantity int
}

func (r *OrderRepository) GetByIdempotencyKey(ctx context.Context, key string) (*models.Order, error) {
	var orderID string
	err := r.db.QueryRow(ctx, `SELECT order_id FROM idempotency_keys WHERE key = $1`, key).Scan(&orderID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: lookup idempotency key: %w", err)
	}
	return r.GetByID(ctx, orderID)
}

func (r *OrderRepository) CheckoutOrder(ctx context.Context, userID int, idempotencyKey string, payFunc func(amount float64) error) (*models.Order, error) {
	// 1. Thread-safe pre-check for idempotency key
	if idempotencyKey != "" {
		existing, err := r.GetByIdempotencyKey(ctx, idempotencyKey)
		if err == nil {
			return existing, nil
		}
		if !errors.Is(err, ErrItemNotFound) {
			return nil, err
		}
	}
	
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	var cartID string
	var cartUpdatedAt time.Time
	err = tx.QueryRow(ctx, `SELECT id, updated_at FROM carts WHERE user_id = $1 FOR UPDATE`, userID).Scan(&cartID, &cartUpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrCartEmpty
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: lock cart: %w", err)
	}
	
	if CartTTL > 0 && time.Since(cartUpdatedAt) > CartTTL {
		_, _ = tx.Exec(ctx, `DELETE FROM carts WHERE id = $1`, cartID)
		return nil, ErrCartEmpty
	}
	
	rows, err := tx.Query(ctx, `
		SELECT i.id, i.name, i.price, i.stock, ci.quantity
		FROM cart_items ci
		JOIN items i ON i.id = ci.item_id
		WHERE ci.cart_id = $1
		ORDER BY i.id
		FOR UPDATE OF i`, cartID)
	if err != nil {
		return nil, fmt.Errorf("postgres: lock cart items: %w", err)
	}
	
	var lines []OrderLineItem
	for rows.Next() {
		var line OrderLineItem
		if err := rows.Scan(&line.ItemID, &line.Name, &line.Price, &line.Stock, &line.Quantity); err != nil {
			rows.Close()
			return nil, fmt.Errorf("postgres: scan cart item: %w", err)
		}
		lines = append(lines, line)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("postgres: iterate lines: %w", err)
	}
	
	if len(lines) == 0 {
		return nil, ErrCartEmpty
	}
	
	var total float64
	orderItems := make([]models.OrderItem, 0, len(lines))
	for _, line := range lines {
		if line.Quantity > line.Stock {
			return nil, fmt.Errorf("%w: item %s",ErrInsufficientStock, line.ItemID)
		}
		subtotal := line.Price * float64(line.Quantity)
		total += subtotal
		orderItems = append(orderItems, models.OrderItem{
			ItemID:    line.ItemID,
			Name:      line.Name,
			Quantity:  line.Quantity,
			UnitPrice: line.Price,
			Subtotal:  subtotal,
		})
	}
	
	// 2. Execute payment before mutating order records
	if payFunc != nil {
		if err := payFunc(total); err != nil {
			return nil, fmt.Errorf("%w: %v", ErrPaymentFailed, err)
		}
	}
	
	var orderID string
	var createdAt time.Time
	err = tx.QueryRow(ctx, `
		INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3)
		RETURNING id, created_at`, userID, total, models.OrderStatusPaid).Scan(&orderID, &createdAt)
	if err != nil {
		return nil, fmt.Errorf("postgres: insert order: %w", err)
	}
	
	for _, item := range orderItems {
		if _, err := tx.Exec(ctx, `
			INSERT INTO order_items (order_id, item_id, name, quantity, unit_price, subtotal)
			VALUES ($1, $2, $3, $4, $5, $6)`,
			orderID, item.ItemID, item.Name, item.Quantity, item.UnitPrice, item.Subtotal); err != nil {
			return nil, fmt.Errorf("postgres: insert order item: %w", err)
		}
		
		if _, err := tx.Exec(ctx, `UPDATE items SET stock = stock - $2, updated_at = now() WHERE id = $1`, item.ItemID, item.Quantity); err != nil {
			return nil, fmt.Errorf("postgres: decrement item stock: %w", err)
		}
	}
	
	if _, err := tx.Exec(ctx, `DELETE FROM carts WHERE id = $1`, cartID); err != nil {
		return nil, fmt.Errorf("postgres: delete completed cart: %w", err)
	}
	
	// 3. Atomically record idempotency key inside the transaction
	if idempotencyKey != "" {
		_, err := tx.Exec(ctx, `INSERT INTO idempotency_keys (key, order_id) VALUES ($1, $2)`, idempotencyKey, orderID)
		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return nil, ErrDuplicateKey
			}
			return nil, fmt.Errorf("postgres: store idempotency key: %w", err)
		}
	}
	
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit checkout tx: %w", err)
	}
	
	return &models.Order{
		ID:        orderID,
		UserID:    userID,
		Items:     orderItems,
		Total:     total,
		Status:    models.OrderStatusPaid,
		CreatedAt: createdAt,
	}, nil
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (*models.Order, error) {
	var order models.Order
	err := r.db.QueryRow(ctx, `SELECT id, user_id, total, status, created_at FROM orders WHERE id = $1`, id).
		Scan(&order.ID, &order.UserID, &order.Total, &order.Status, &order.CreatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: query order: %w", err)
	}
	
	rows, err := r.db.Query(ctx, `SELECT item_id, name, quantity, unit_price, subtotal FROM order_items WHERE order_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("postgres: query order items: %w", err)
	}
	defer rows.Close()
	
	for rows.Next() {
		var item models.OrderItem
		if err := rows.Scan(&item.ItemID, &item.Name, &item.Quantity, &item.UnitPrice, &item.Subtotal); err != nil {
			return nil, fmt.Errorf("postgres: scan order item: %w", err)
		}
		order.Items = append(order.Items, item)
	}
	return &order, rows.Err()
}

func (r *OrderRepository) ListByUserID(ctx context.Context, userID int) ([]*models.Order, error) {
	rows, err := r.db.Query(ctx, `SELECT id FROM orders WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, fmt.Errorf("postgres: list user order ids: %w", err)
	}
	defer rows.Close()
	
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("postgres: scan order id: %w", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	
	orders := make([]*models.Order, 0, len(ids))
	for _, id := range ids {
		order, err := r.GetByID(ctx, id)
		if err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *OrderRepository) Cancel(ctx context.Context, id string) (*models.Order, error) {
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("postgres: begin tx: %w", err)
	}
	defer tx.Rollback(ctx)
	
	var status models.OrderStatus
	err = tx.QueryRow(ctx, `SELECT status FROM orders WHERE id = $1 FOR UPDATE`, id).Scan(&status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrItemNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("postgres: lock order: %w", err)
	}
	if status == models.OrderStatusCancelled {
		return r.GetByID(ctx, id)
	}
	
	rows, err := tx.Query(ctx, `SELECT item_id, quantity FROM order_items WHERE order_id = $1`, id)
	if err != nil {
		return nil, fmt.Errorf("postgres: load order items for restock: %w", err)
	}
	
	type RestockLine struct {
		ItemID   string
		Quantity int
	}
	var lines []RestockLine
	for rows.Next() {
		var line RestockLine
		if err := rows.Scan(&line.ItemID, &line.Quantity); err != nil {
			rows.Close()
			return nil, fmt.Errorf("postgres: scan restock item: %w", err)
		}
		lines = append(lines, line)
	}
	rows.Close()
	
	for _, line := range lines {
		if _, err := tx.Exec(ctx, `UPDATE items SET stock = stock + $2, updated_at = now() WHERE id = $1`, line.ItemID, line.Quantity); err != nil {
			return nil, fmt.Errorf("postgres: restock item: %w", err)
		}
	}
	
	if _, err := tx.Exec(ctx, `UPDATE orders SET status = $2 WHERE id = $1`, id, models.OrderStatusCancelled); err != nil {
		return nil, fmt.Errorf("postgres: update order status: %w", err)
	}
	
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("postgres: commit cancel tx: %w", err)
	}
	return r.GetByID(ctx, id)
}
