package store

import (
	"checkout-api/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	//conn *pgx.Conn
	conn *pgxpool.Pool
}

// NewPostgresStore creates a Store pre-loaded with seed data.
//func NewPostgresStore(conn *pgx.Conn) *PostgresStore {
//	s := &PostgresStore{
//		conn: conn,
//	}
//	return s
//}

func NewPostgresStore(conn *pgxpool.Pool) *PostgresStore {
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
func (s *PostgresStore) GetItem(id int) *models.Item {
	// TODO: query a single item with conn.QueryRow()
	ctx := context.Background()
	row := s.conn.QueryRow(ctx, "select id, name, description, price, stock, created_at from items where id=$1", id)
	var item models.Item
	err := row.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		return nil
	}
	return &item
}

func (s *PostgresStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()
	ctx := context.Background()
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil
	}
	defer tx.Rollback(ctx)

	var orderID int
	err = tx.QueryRow(ctx,
		"insert into orders (user_id, total, status) "+
			"values ($1, $2, $3) returning id;",
		userID, total, status).Scan(&orderID)
	if err != nil {
		return nil
	}

	for _, lineItem := range items {
		var stock int
		err = tx.QueryRow(
			ctx,
			"select stock from items where id=$1 for update",
			lineItem.ItemID).Scan(&stock)
		if err != nil {
			return nil
		}

		if stock < lineItem.Quantity {
			fmt.Println("Not enough stock")
			return nil
		}

		// for demo
		time.Sleep(5 * time.Second)

		_, err = tx.Exec(
			ctx,
			"update items set stock = stock - $1 where id=$2",
			lineItem.Quantity, lineItem.ItemID)
		if err != nil {
			return nil
		}
		fmt.Printf("User %d updated stock\n", userID)
		_, err = tx.Exec(
			ctx,
			"insert into order_items"+
				" (order_id, item_id, price, quantity) "+
				"values ($1, $2, $3, $4);",
			orderID, lineItem.ItemID, lineItem.Price, lineItem.Quantity)
		if err != nil {
			return nil
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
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
	var cartID int
	err = tx.QueryRow(
		ctx,
		"insert into carts (user_id) "+
			"values ($1) returning id;",
		cart.UserID).Scan(&cartID)
	if err != nil {
		return
	}

	for _, lineItem := range cart.Items {
		_, err = tx.Exec(
			ctx,
			"insert into cart_items "+
				"(cart_id, item_id, quantity) values ($1, $2, $3)",
			cartID, lineItem.ItemID, lineItem.Quantity)
		if err != nil {
			return
		}
	}

	err = tx.Commit(ctx)
	if err != nil {
		return
	}

}

func (s *PostgresStore) GetUserCart(userID int) *models.Cart {
	ctx := context.Background()
	var cartID int
	err := s.conn.QueryRow(
		ctx,
		"select id from carts "+
			"where user_id=$1",
		userID).Scan(&cartID)
	if err != nil {
		return nil
	}

	rows, err := s.conn.Query(
		ctx,
		"select cart_items.item_id, cart_items.quantity, items.price "+
			"from cart_items join items "+
			"on cart_items.item_id = items.id "+
			"where cart_id=$1", cartID)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var items []models.LineItem

	for rows.Next() {
		var item models.LineItem
		err := rows.Scan(&item.ItemID, &item.Quantity, &item.Price)
		if err != nil {
			return nil
		}
		items = append(items, item)
	}

	return &models.Cart{
		ID:     cartID,
		UserID: userID,
		Items:  items,
	}
}

func (s *PostgresStore) DeleteUserCart(userID int) {
	ctx := context.Background()
	_, err := s.conn.Exec(
		ctx,
		"delete from carts where user_id=$1", userID)
	if err != nil {
		return
	}
}

func (s *PostgresStore) UpdateCartItem(userID int, itemID int, quantity int) bool {
	ctx := context.Background()
	_, err := s.conn.Exec(
		ctx,
		"update cart_items set quantity=$1 "+
			"from carts where cart_items.cart_id = carts.id "+
			"and carts.user_id=$2 and cart_items.item_id=$3",
		quantity, userID, itemID)
	if err != nil {
		return false
	}
	return true
}

func (s *PostgresStore) RemoveCartItem(userID int, itemID int) bool {
	ctx := context.Background()
	_, err := s.conn.Exec(
		ctx,
		"delete from cart_items using carts "+
			"where cart_items.cart_id = carts.id "+
			"and carts.user_id=$1 and cart_items.item_id = $2",
		userID, itemID)
	if err != nil {
		return false
	}
	return true
}

func (s *PostgresStore) CreateUser(username, password string) {
	ctx := context.Background()
	_, err := s.conn.Exec(
		ctx,
		"insert into users (username, password) "+
			"values ($1, $2)",
		username, password)
	if err != nil {
		return
	}
}
