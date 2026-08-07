package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is a Postgres-backed store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a Store backed by a connection pool.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.pool.Query(ctx, "select id, name, description, price, stock, created_at from items")
	if err != nil {
		return nil, fmt.Errorf("failed to run query on GetItems: %w", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
		if err != nil {
			// Handle the scan error, potentially breaking the loop or logging and continuing
			fmt.Printf("unable to scan row: %v\n", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *PostgresStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	itemRow := s.pool.QueryRow(ctx, "SELECT id, name, description, price, stock, created_at FROM items WHERE id = $1", id)
	var item models.Item

	err := itemRow.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("getting item: %w", err)
	}

	return &item, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(context.Background())

	var orderID int
	err = tx.QueryRow(ctx,
		"INSERT INTO orders (user_id, total, status) VALUES ($1, $2, $3) RETURNING id",
		userID, total, status).Scan(&orderID)
	if err != nil {
		return nil, fmt.Errorf("inserting order: %w", err)
	}

	for _, item := range items {
		// A failed payment must not consume stock: the order row is recorded
		// as an audit trail, but nothing is reserved.
		if status != "failed" {
			tag, err := tx.Exec(ctx,
				"UPDATE items SET stock = stock - $1 WHERE id = $2 AND stock >= $1",
				item.Quantity, item.ItemID)
			if err != nil {
				return nil, fmt.Errorf("deducting stock: %w", err)
			}
			if tag.RowsAffected() == 0 {
				var exists bool
				if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM items WHERE id = $1)", item.ItemID).Scan(&exists); err != nil {
					return nil, fmt.Errorf("checking item %d: %w", item.ItemID, err)
				}
				if !exists {
					return nil, fmt.Errorf("deducting stock for item %d: %w", item.ItemID, ErrItemNotFound)
				}
				return nil, fmt.Errorf("deducting stock for item %d: %w", item.ItemID, ErrInsufficientStock)
			}
		}

		_, err = tx.Exec(ctx,
			"INSERT INTO order_items (order_id, item_id, price, quantity) VALUES ($1, $2, $3, $4)",
			orderID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("inserting order item: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("committing transaction: %w", err)
	}

	return &models.Order{ID: orderID, UserID: userID, Items: items, Total: total, Status: status}, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(ctx, "INSERT INTO carts (id,user_id) values ($1,$2)", cart.ID, cart.UserID)
	if err != nil {
		if isUniqueViolation(err) {
			return fmt.Errorf("inserting into carts: %w", ErrCartExists)
		}
		return fmt.Errorf("inserting into carts: %w", err)

	}

	for _, item := range cart.Items {
		_, err = tx.Exec(ctx, "INSERT INTO cart_items (cart_id,item_id,price,quantity) values ($1,$2,$3,$4)", cart.ID, item.ItemID, item.Price, item.Quantity)

		if err != nil {
			return fmt.Errorf("inserting into cart_items: %w", err)
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cartID string
	err := s.pool.QueryRow(ctx, "SELECT id FROM carts WHERE user_id = $1", userID).Scan(&cartID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil // no cart for this user
		}
		return nil, fmt.Errorf("getting cart: %w", err)
	}

	lineItemRows, err := s.pool.Query(ctx, "SELECT item_id, price, quantity FROM cart_items WHERE cart_id =$1", cartID)
	if err != nil {
		return nil, fmt.Errorf("getting user_cart: %w", err)
	}

	defer lineItemRows.Close()

	var userCart models.Cart
	lineItems := make([]models.LineItem, 0)

	for lineItemRows.Next() {
		var lineItem models.LineItem
		err := lineItemRows.Scan(&lineItem.ItemID, &lineItem.Price, &lineItem.Quantity)
		if err != nil {
			// Handle the scan error, potentially breaking the loop or logging and continuing
			// fmt.Printf("unable to scan row: %v\n", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		lineItems = append(lineItems, lineItem)
	}
	if lineItemRows.Err() != nil {
		return nil, lineItemRows.Err()
	}

	userCart.UserID = userID
	userCart.Items = lineItems
	userCart.ID = cartID

	return &userCart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("beginning transaction: %w", err)
	}
	defer tx.Rollback(context.Background())

	_, err = tx.Exec(ctx,
		"DELETE FROM cart_items WHERE cart_id = (SELECT id FROM carts WHERE user_id = $1)", userID)
	if err != nil {
		return fmt.Errorf("deleting cart items: %w", err)
	}

	_, err = tx.Exec(ctx, "DELETE FROM carts WHERE user_id = $1", userID)
	if err != nil {
		return fmt.Errorf("deleting cart: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("committing transaction: %w", err)
	}
	return nil
}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		"UPDATE cart_items SET quantity = $3 WHERE cart_id = (SELECT id FROM carts WHERE user_id = $1) AND item_id = $2",
		userID, itemID, quantity)
	if err != nil {
		return false, fmt.Errorf("updating cart item: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	tag, err := s.pool.Exec(ctx,
		"DELETE FROM cart_items WHERE cart_id = (SELECT id FROM carts WHERE user_id = $1) AND item_id = $2",
		userID, itemID)
	if err != nil {
		return false, fmt.Errorf("removing cart item: %w", err)
	}
	return tag.RowsAffected() > 0, nil
}

func (s *PostgresStore) CreateUser(ctx context.Context, username string, password string) (*models.User, error) {
	row := s.pool.QueryRow(ctx,
		"INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id, username, password, created_at",
		username, password)
	var user models.User
	if err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt); err != nil {
		if isUniqueViolation(err) {
			return nil, fmt.Errorf("creating user: %w", ErrUsernameTaken)
		}
		return nil, fmt.Errorf("creating user: %w", err)
	}
	return &user, nil
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	row := s.pool.QueryRow(ctx,
		"SELECT id, username, password, created_at FROM users WHERE username = $1", username)
	var user models.User
	err := row.Scan(&user.ID, &user.Username, &user.Password, &user.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("getting user: %w", err)
	}
	return &user, nil
}
