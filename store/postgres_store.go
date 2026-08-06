package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"
	"log"
	"reflect"
	"sort"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a Store preloaded with seed data.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

var ErrUsernameTaken = errors.New("username already taken")
var ErrIdempotencyConflict = errors.New("same idempotency key on a different request")

func (s *PostgresStore) CreateUser(ctx context.Context, username string, password string) (*models.User, error) {
	query := `INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id`
	user := &models.User{
		Username: username,
		Password: password,
	}
	err := s.pool.QueryRow(ctx, query, username, password).Scan(&user.ID)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, ErrUsernameTaken
		}
		return nil, fmt.Errorf("error creating user: %w", err)
	}
	return user, nil
}

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.pool.Query(ctx, "select * from items")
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
	query := `SELECT id, name, description, price, stock, created_at FROM items WHERE id = $1`
	var item models.Item
	err := s.pool.QueryRow(ctx, query, id).Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get item %d: %w", id, err)
	}
	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, idempotencyKey string, userID int, items []models.LineItem, total int, status string) (order *models.Order, existed bool, err error) {
	existingOrderQuery := `SELECT id, user_id, total, status, created_at FROM orders WHERE idempotency_key = $1;`
	var existingOrder models.Order
	err = s.pool.QueryRow(ctx, existingOrderQuery, idempotencyKey).Scan(&existingOrder.ID, &existingOrder.UserID, &existingOrder.Total, &existingOrder.Status, &existingOrder.CreatedAt)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, false, fmt.Errorf("failed to get order: %w", err)
		}
	} else {
		// there is already a request with the same idempotency key; return it if it matches the parameters,
		// otherwise 409 conflict
		existingItemsQuery := `SELECT item_id, quantity, price FROM order_items WHERE order_id = $1 ORDER BY item_id;`
		rows, err := s.pool.Query(ctx, existingItemsQuery, existingOrder.ID)
		if err != nil {
			return nil, true, fmt.Errorf("failed to get order items: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var item models.LineItem
			err = rows.Scan(&item.ItemID, &item.Quantity, &item.Price)
			if err != nil {
				return nil, true, fmt.Errorf("failed to get order items: %w", err)
			}
			existingOrder.Items = append(existingOrder.Items, item)
		}
		if err := rows.Err(); err != nil {
			return nil, true, fmt.Errorf("failed to get order items: %w", err)
		}

		sortedIncoming := make([]models.LineItem, len(items))
		copy(sortedIncoming, items)
		sort.Slice(sortedIncoming, func(i, j int) bool {
			return sortedIncoming[i].ItemID < sortedIncoming[j].ItemID
		})

		if existingOrder.UserID != userID ||
			existingOrder.Total != total ||
			existingOrder.Status != status ||
			!reflect.DeepEqual(existingOrder.Items, sortedIncoming) {
			return nil, true, ErrIdempotencyConflict
		}

		return &existingOrder, true, nil
	}

	// there is no request with the given idempotency key; create new request for real
	order = &models.Order{
		UserID:         userID,
		Items:          items,
		Total:          total,
		Status:         status,
		IdempotencyKey: idempotencyKey,
	}

	orderQuery := `INSERT INTO orders (user_id, total, status, idempotency_key)
					VALUES ($1, $2, $3, $4)
                	RETURNING id, created_at;`

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	err = tx.QueryRow(ctx, orderQuery, order.UserID, order.Total, order.Status, order.IdempotencyKey).Scan(&order.ID, &order.CreatedAt)
	if err != nil {
		return nil, false, fmt.Errorf("failed to insert order: %w", err)
	}

	+
	// RACE CONDITION TEST START (SHOULD NORMALLY BE COMMENTED)
	getStockQueryRace := `SELECT stock FROM items WHERE id = $1 FOR UPDATE;` // add/remove FOR UPDATE
	decreaseStockQueryRace := `UPDATE items SET stock = $1 WHERE id = $2;`
	// RACE CONDITION TEST END

	// COMMENT DURING RACE CONDITION TEST
	//updateStockQuery := `UPDATE items SET stock = stock - $1 WHERE id = $2;`
	// COMMENT DURING RACE CONDITION TEST

	orderItemQuery := `INSERT INTO order_items (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4);`
	for _, lineItem := range order.Items {

		// RACE CONDITION TEST START (SHOULD NORMALLY BE COMMENTED)
		var stock int
		err = tx.QueryRow(ctx, getStockQueryRace, lineItem.ItemID).Scan(&stock)
		if err != nil {
			return nil, false, fmt.Errorf("failed to update stock: %w", err)
		}
		if stock < lineItem.Quantity {
			log.Printf("not enough stock")
			return nil, false, fmt.Errorf("not enough stock")
		}
		time.Sleep(100 * time.Millisecond) // just to make sure
		_, err = tx.Exec(ctx, decreaseStockQueryRace, stock-lineItem.Quantity, lineItem.ItemID)
		if err != nil {
			return nil, false, fmt.Errorf("failed to decrease stock: %w", err)
		}
		// RACE CONDITION TEST END

		// COMMENT DURING RACE CONDITION TEST
		//_, err = tx.Exec(ctx, updateStockQuery, lineItem.Quantity, lineItem.ItemID)
		//if err != nil {
		//	return nil, false, fmt.Errorf("failed to update stock: %w", err)
		//}
		// COMMENT DURING RACE CONDITION TEST
		_, err = tx.Exec(ctx, orderItemQuery, order.ID, lineItem.ItemID, lineItem.Price, lineItem.Quantity)
		if err != nil {
			return nil, false, fmt.Errorf("failed to insert line item %d: %w", lineItem.ItemID, err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return nil, false, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return order, false, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	existsQuery := `SELECT EXISTS(SELECT 1 FROM cart_items WHERE user_id = $1)`
	var exists bool
	err := s.pool.QueryRow(ctx, existsQuery, cart.UserID).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check if cart exists: %w", err)
	}
	if exists {
		return fmt.Errorf("cart already exists")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	itemQuery := `INSERT INTO cart_items (user_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)`
	for _, lineItem := range cart.Items {
		_, err = tx.Exec(ctx, itemQuery, cart.UserID, lineItem.ItemID, lineItem.Price, lineItem.Quantity)
		if err != nil {
			return fmt.Errorf("failed to insert cart item %d: %w", lineItem.ItemID, err)
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	cart := models.Cart{
		UserID: userID,
	}

	itemQuery := `SELECT item_id, price, quantity FROM cart_items WHERE user_id = $1`
	rows, err := s.pool.Query(ctx, itemQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get cart items for user %d: %w", userID, err)
	}
	defer rows.Close()

	for rows.Next() {
		var item models.LineItem
		err := rows.Scan(&item.ItemID, &item.Price, &item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("failed to scan cart items for user %d: %w", userID, err)
		}
		cart.Items = append(cart.Items, item)
	}

	return &cart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	query := `DELETE FROM cart_items WHERE user_id = $1`
	_, err := s.pool.Exec(ctx, query, userID)
	if err != nil {
		return fmt.Errorf("failed to delete cart items for user %d: %w", userID, err)
	}
	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) error {
	query := `UPDATE cart_items SET quantity = $1 WHERE user_id = $2 AND item_id = $3`
	_, err := s.pool.Exec(ctx, query, quantity, userID, itemID)
	if err != nil {
		return fmt.Errorf("failed to update cart item %d for user %d: %w", itemID, userID, err)
	}
	return nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) error {
	query := `DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2`
	_, err := s.pool.Exec(ctx, query, userID, itemID)
	if err != nil {
		return fmt.Errorf("failed to remove cart item %d for user %d: %w", itemID, userID, err)
	}
	return nil
}
