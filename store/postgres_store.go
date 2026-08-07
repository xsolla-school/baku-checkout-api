package store

import (
	"checkout-api/models"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// PostgresStore is an in-memory store for items and orders.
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
func (s *PostgresStore) GetItem(ctx context.Context, itemID int) (*models.Item, error) {
	// TODO: query a single item with conn.QueryRow()
	row := s.conn.QueryRow(ctx, "SELECT ID, description, name, price, stock, created_at from items where ID = $1", itemID)

	var item models.Item
	err := row.Scan(&item.ID, &item.Description, &item.Name, &item.Price, &item.Stock, &item.CreatedAt)
	if err != nil {
		return nil, err
	}

	return &item, nil
}
func (s *PostgresStore) SaveIdempotencyKey(ctx context.Context, tx pgx.Tx, key string, order *models.Order) error {
	_, err := tx.Exec(ctx, "INSERT INTO idempotency_keys (key, userid, orderid) values($1, $2, $3)", key, order.UserID, order.ID)
	if err != nil {
		return err
	}

	return nil
}

func (s *PostgresStore) GetIdempotencyKey(ctx context.Context, idempotencyKey string) (*models.IdemKeyStruct, error) {
	var st models.IdemKeyStruct

	err := s.conn.QueryRow(ctx, "SELECT orderid, expiredate, userid FROM idempotency_keys WHERE key = $1 ", idempotencyKey).Scan(&st.OrderId, &st.ExpiresAt, &st.UserId)
	if err != nil {
		return nil, err
	}

	return &st, nil
}

func (s *PostgresStore) DeleteIdempotencyKey(ctx context.Context, idempotencyKey string) error {
	if _, err := s.conn.Exec(ctx, "DELETE FROM idempotency_keys WHERE key = $1", idempotencyKey); err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, idempotencyKey string, items []models.LineItem, total int, status string) (*models.Order, error) {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	// Use transaction with conn.Begin(), conn.Exec()
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return nil, err
	}

	defer tx.Rollback(ctx)

	userOrder := models.Order{
		UserID: userID,
		Total:  total,
		Status: status,
		Items:  items,
	}
	if userOrder.Status != "paid" {
		return nil, fmt.Errorf("order status is not paid")
	}

	for _, item := range items {

		var stock int

		err := tx.QueryRow(
			ctx,
			`SELECT stock
			 FROM items
			 WHERE id = $1
			 FOR UPDATE`,
			item.ItemID,
		).Scan(&stock)

		if err != nil {
			return nil, fmt.Errorf(
				"failed to get stock for item %d: %w",
				item.ItemID,
				err,
			)
		}

		if stock < item.Quantity {
			return nil, fmt.Errorf(
				"not enough stock for item: remaining %d, requested %d",
				stock,
				item.Quantity,
			)
		}

		// Decrease stock while the row is locked.
		_, err = tx.Exec(
			ctx,
			`UPDATE items
			 SET stock = stock - $1
			 WHERE id = $2`,
			item.Quantity,
			item.ItemID,
		)

		if err != nil {
			return nil, fmt.Errorf(
				"failed to update stock for item %d: %w",
				item.ItemID,
				err,
			)
		}
	}

	row := tx.QueryRow(ctx, "INSERT INTO orders (user_id, total, status) values($1, $2, $3) RETURNING id", userID, total, status)

	if err := row.Scan(&userOrder.ID); err != nil {
		return nil, fmt.Errorf("error occurred in order creation: %w", err)
	}

	for _, item := range items {
		_, err := tx.Exec(ctx, "INSERT INTO order_items (order_id, item_id, price, quantity) values($1, $2, $3, $4)", userOrder.ID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			return nil, fmt.Errorf("error occurred in adding items into order: %w", err)
		}
	}

	if err := s.SaveIdempotencyKey(ctx, tx, idempotencyKey, &userOrder); err != nil {
		return nil, fmt.Errorf("error occured when saving idempotency record: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("error in committing the order changes in DB: %w", err)
	}

	return &userOrder, nil
}

func (s *PostgresStore) GetUserOrder(ctx context.Context, orderID int) (*models.Order, error) {
	var userOrder models.Order
	found := false
	rows, err := s.conn.Query(ctx, "SELECT o.id, o.user_id, o.total, o.status, oi.item_id, oi.price, oi.quantity FROM orders o JOIN order_items oi ON o.id = oi.order_id WHERE o.id = $1", orderID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		found = true
		var lineItem models.LineItem
		if err := rows.Scan(
			&userOrder.ID,
			&userOrder.UserID,
			&userOrder.Total,
			&userOrder.Status,
			&lineItem.ItemID,
			&lineItem.Price,
			&lineItem.Quantity); err != nil {
			return nil, err
		}
		userOrder.Items = append(userOrder.Items, lineItem)
	}
	if !found {
		return nil, fmt.Errorf(" order not found! ")
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	defer rows.Close()

	return &userOrder, nil
}

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	// TODO: implement
	tx, err := s.conn.Begin(ctx)
	if err != nil {
		return err
	}

	defer tx.Rollback(ctx)

	res := tx.QueryRow(ctx, "INSERT INTO carts( userid, updatetime) values( $1, $2) RETURNING id", cart.UserID, cart.UpdateTime)

	if err := res.Scan(&cart.ID); err != nil {
		var pgxErr *pgconn.PgError
		if errors.As(err, &pgxErr) && pgxErr.Code == "23503" {
			return fmt.Errorf("user does not exist")
		}
		if errors.As(err, &pgxErr) && pgxErr.Code == "23505" {
			return fmt.Errorf("cart already exists for this user")
		}

		return fmt.Errorf("Failed to create cart: " + err.Error())
	}

	for _, lineCart := range cart.Items {
		_, err := tx.Exec(ctx, "INSERT INTO cart_items(cart_id, item_id, quantity) values($1, $2, $3)", cart.ID, lineCart.ItemID, lineCart.Quantity)
		if err != nil {
			return fmt.Errorf("Error occurred in lineItem inserting" + err.Error())
		}
	}

	return tx.Commit(ctx)

}

func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	// TODO: implement
	var userCart models.Cart
	var lineItems []models.LineItem

	rows, err := s.conn.Query(ctx, "SELECT i.id, c.id, c.userID, i.price, ci.quantity FROM carts c JOIN cart_items ci on c.id = ci.cart_id JOIN items i on ci.item_id = i.id WHERE c.userid = $1", userID)
	if err != nil {
		return nil, fmt.Errorf("%w Error occured", err)
	}
	defer rows.Close()

	for rows.Next() {
		var lineItem models.LineItem

		err := rows.Scan(&lineItem.ItemID, &userCart.ID, &userCart.UserID, &lineItem.Price, &lineItem.Quantity)
		if err != nil {
			return nil, fmt.Errorf(err.Error())
		}

		lineItems = append(lineItems, lineItem)
	}

	userCart.Items = lineItems

	return &userCart, nil
}

func (s *PostgresStore) DeleteUserCart(ctx context.Context, userID int) error {
	// TODO: implement
	_, err := s.conn.Exec(ctx, "DELETE FROM carts WHERE userID = $1", userID)
	if err != nil {
		return fmt.Errorf(err.Error())
	}

	return nil

}

func (s *PostgresStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) error {
	// TODO: implement
	result, err := s.conn.Exec(ctx, "UPDATE cart_items ci SET quantity = $1 FROM carts c WHERE ci.cart_id = c.id AND ci.item_id = $2 AND c.userid = $3", quantity, itemID, userID)
	if err != nil {
		return fmt.Errorf(err.Error())
	}

	if result.RowsAffected() == 0 {
		return fmt.Errorf("item not found in cart")
	}

	return nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) error {
	// TODO: implement
	res, err := s.conn.Exec(ctx, "DELETE FROM cart_items ci USING carts c where c.id = ci.cart_id AND ci.item_id = $1 AND c.userID = $2", itemID, userID)
	if res.RowsAffected() == 0 {
		return fmt.Errorf("item not found in the user cart")
	}
	if err != nil {
		return err
	}
	return nil
}

func (s *PostgresStore) SignUp(ctx context.Context, username string, password string) (*models.User, error) {
	var userS models.User

	err := s.conn.QueryRow(
		ctx, "INSERT INTO  users(username, password) VALUES($1, $2) RETURNING id, username", username, password,
	).Scan(&userS.ID, &userS.Username)
	if err != nil {
		return nil, err
	}
	return &userS, nil
}
