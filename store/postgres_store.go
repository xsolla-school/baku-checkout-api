package store

import (
	"checkout-api/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is a postgres store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool
}

// NewPostgresStore creates a Store connected to postgres.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

// GetItems returns all available items from postgres.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	rows, err := s.pool.Query(ctx, "select * from items")
	if err != nil {
		return nil, fmt.Errorf("%w: failed to run query on GetItems", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		var createdAt time.Time
		// mapping to item.StockSize since that's what's used in this repo's models.Item
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.StockSize, &createdAt)
		if err != nil {
			fmt.Printf("unable to scan row: %v\n", err)
			return nil, fmt.Errorf("unable to scan row: %w", err)
		}
		items = append(items, &item)
	}
	if rows.Err() != nil {
		return nil, err
	}

	return items, nil
}
func (s *PostgresStore) GetItem(id int) *models.Item {
	ctx := context.Background()
	var item models.Item
	var createdAt time.Time

	//here i used $1 as placeholder for the item id to prevent sql injection, as task requires
	query := `SELECT id,name,description,price,stock,created_at FROM items WHERE id = $1`

	err := s.pool.QueryRow(ctx, query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Description,
		&item.Price,
		&item.StockSize,
		&createdAt,
	)
	if err != nil {
		fmt.Printf("unable to scan row: %v\n", err)
		return nil
	}

	return &item
}

// new item record into the items table
func (s *PostgresStore) CreateItem(item *models.Item) {

	ctx := context.Background()
	query := `INSERT INTO items (name,description,price,stock) VALUES ($1,$2,$3,$4) RETURNING id `
	//returning id just for it to give the serial
	err := s.pool.QueryRow(ctx, query, item.Name, item.Description, item.Price, item.StockSize).Scan(&item.ID)
	if err != nil {
		fmt.Printf("Createitem error: %v\n", err)
		return
	}
}

func (s *PostgresStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {

	ctx := context.Background()

	transaction, err := s.pool.Begin(ctx)

	if err != nil {
		fmt.Printf("createorder failed to begin transaction: %v\n", err)
		return nil
	}
	//this is to make sure if func fails, transaction is undone
	defer transaction.Rollback(ctx)

	var orderID int
	insertOrderQuery := `INSERT INTO orders (user_id,total_price,status) VALUES ($1,$2,$3) RETURNING id`

	err = transaction.QueryRow(ctx, insertOrderQuery, userID, total, status).Scan(&orderID)
	if err != nil {
		fmt.Printf("createorder failed to insert order: %v\n", err)
		return nil
	}

	insertItemQuery := `INSERT INTO order_items (order_id,item_id,quantity,price) VALUES ($1,$2,$3,$4)`

	for _, item := range items {
		_, err = transaction.Exec(ctx, insertItemQuery, orderID, item.ItemID, item.Quantity, item.Price)
		if err != nil {
			fmt.Printf("createorder failed to insert LineItem %d: %v\n", item.ItemID, err)
			return nil
		}
	}

	err = transaction.Commit(ctx)
	if err != nil {
		fmt.Printf("createorder failed to commit transaction %d: %v\n", orderID, err)
		return nil
	}

	return &models.Order{
		ID:         orderID,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}

}

func (s *PostgresStore) GetOrdersByUserID(userID int) []*models.Order {
	ctx := context.Background()
	query := `SELECT id, user_id, total_price, status FROM orders WHERE user_id = $1`

	rows, err := s.pool.Query(ctx, query, userID)
	if err != nil {
		fmt.Printf("getordersbyuserid failed to run query: %v\n", err)
		return nil
	}
	defer rows.Close()

	var orders []*models.Order
	for rows.Next() {
		var order models.Order

		err := rows.Scan(&order.ID, &order.UserID, &order.TotalPrice, &order.Status)
		if err != nil {
			fmt.Printf("getordersbyuserid scan error: %v\n", err)
			continue
		}

		lineItemsQuery := `SELECT item_id,quantity,price FROM order_items WHERE order_id = $1`
		itemRows, err := s.pool.Query(ctx, lineItemsQuery, order.ID)
		if err == nil {

			for itemRows.Next() {
				var lineItem models.LineItem
				if err := itemRows.Scan(&lineItem.ItemID, &lineItem.Quantity, &lineItem.Price); err == nil {
					order.Items = append(order.Items, lineItem)
				}
			}
			itemRows.Close()
		}
		orders = append(orders, &order)
	}

	return orders
}

func (s *PostgresStore) CreateUserCart(cart *models.Cart) {
	ctx := context.Background()
	query := `INSERT INTO carts (user_id) VALUES ($1) ON CONFLICT (user_id) DO UPDATE SET updated_at = NOW() RETURNING id, updated_at`
	err := s.pool.QueryRow(ctx, query, cart.UserID).Scan(&cart.ID, &cart.UpdatedAt)
	if err != nil {
		fmt.Printf("createusercart error: %v\n", err)
		return
	}

}

func (s *PostgresStore) GetUserCart(userID int) *models.Cart {
	ctx := context.Background()

	var cart models.Cart

	cartQuery := `SELECT id, user_id, updated_at FROM carts WHERE user_id = $1`
	err := s.pool.QueryRow(ctx, cartQuery, userID).Scan(&cart.ID, &cart.UpdatedAt)
	if err != nil {
		fmt.Printf("getusercart failed to run query: %v\n", err)
		return nil
		//no cart found is not an error, rather a valid scenario

	}

	//now getting cart items
	itemsQuery := `SELECT ci.item_id,ci.quantity,ci.price FROM cart_items ci JOIN items i ON ci.item_id = i.id WHERE ci.cart_id = $1`

	rows, err := s.pool.Query(ctx, itemsQuery, cart.ID)

	if err != nil {
		return &cart
	}

	defer rows.Close()

	for rows.Next() {
		var lineItem models.LineItem
		if err := rows.Scan(&lineItem.ItemID, &lineItem.Quantity, &lineItem.Price); err == nil {
			cart.Items = append(cart.Items, lineItem)
		}
	}

	return &cart
}

func (s *PostgresStore) UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error) {
	ctx := context.Background()

	//gotta ensure the cart exists first
	cart := s.GetUserCart(userID)

	if cart == nil {
		cart = &models.Cart{UserID: userID}
		s.CreateUserCart(cart)
	}
	upsertQuery := `INSERT INTO cart_items (cart_id,item_id,quantity) VALUES ($1,$2,$3) ON CONFLICT(cart_id,item_id) DO UPDATE SET quantity = EXCLUDED.quantity, updated_at = NOW() RETURNING cart_id, item_id, quantity`

	_, err := s.pool.Exec(ctx, upsertQuery, cart.ID, itemID, quantity)
	if err != nil {
		fmt.Printf("failed to update cart item: %v\n", err)
		return nil, err
	}
	return s.GetUserCart(userID), nil
}

func (s *PostgresStore) DeleteCartItem(userID int, itemID int) (*models.Cart, bool, error) {
	ctx := context.Background()

	cart := s.GetUserCart(userID)
	if cart == nil {
		return nil, false, nil
	}

	deleteQuery := `DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`

	result, err := s.pool.Exec(ctx, deleteQuery, cart.ID, itemID)
	if err != nil {
		fmt.Printf("failed to delete cart item: %v\n", err)
		return nil, false, err
	}
	//this will let us know if an item was actually removed
	rowsAffected := result.RowsAffected()
	return s.GetUserCart(userID), rowsAffected > 0, nil
}

func (s *PostgresStore) DeleteUserCart(userID int) {
	ctx := context.Background()

	query := `DELETE FROM carts WHERE user_id = $1`

	_, err := s.pool.Exec(ctx, query, userID)

	if err != nil {
		fmt.Printf("failed to delete user cart: %v\n", err)
	}
}

func (s *PostgresStore) ReserveIdempotencyRecord(key string, requestBody []byte, idempotencyCacheDuration time.Duration) (*models.IdempotencyRecord, string) {

	ctx := context.Background()

	insertQuery := `INSERT INTO idempotency_records (key, request_body, status_code, completed, created_at) VALUES ($1, $2, 0, false, NOW()) RETURNING id, key, request_body, status_code, response_body, completed, created_at`

	_, err := s.pool.Exec(ctx, insertQuery, key, requestBody)

	if err == nil {
		return &models.IdempotencyRecord{
			Key:         key,
			RequestBody: requestBody,
			Completed:   false,
		}, models.IdempotencyReserved
	}
	var existingRecord models.IdempotencyRecord
	selectQuery := `SELECT key, request_body, status_code, response_body, completed, created_at FROM idempotency_records WHERE key = $1`
	err = s.pool.QueryRow(ctx, selectQuery, key).Scan(&existingRecord.Key, &existingRecord.RequestBody, &existingRecord.StatusCode, &existingRecord.ResponseBody, &existingRecord.Completed, &existingRecord.CreatedAt)

	if err != nil {
		return nil, models.IdempotencyConflict
	}

	if existingRecord.Completed {
		return &existingRecord, models.IdempotencyCached
	}
	return &existingRecord, models.IdempotencyProcessing

}

// this will save final http status and response to db
func (s *PostgresStore) CompleteIdempotencyRecord(record *models.IdempotencyRecord, statusCode int, contentType string, responseBody []byte) {
	ctx := context.Background()

	updateQuery := `UPDATE idempotency_records SET status_code = $1, content_type = $2, response_body = $3, completed = true WHERE key = $4`

	_, err := s.pool.Exec(ctx, updateQuery, statusCode, contentType, responseBody, record.Key)
	if err != nil {
		fmt.Printf("failed to complete idempotency record: %v\n", err)
		return
	}
}

func (s *PostgresStore) CreateUser(ctx context.Context, username string, passwordHash string) (*models.User, error) {
	var user models.User

	query := `INSERT INTO users (username, password_hash, created_at) VALUES ($1, $2, NOW()) RETURNING id, username, created_at`
	err := s.pool.QueryRow(ctx, query, username, passwordHash).Scan(&user.ID, &user.Username, &user.CreatedAt)
	if err != nil {
		fmt.Printf("create user failed: %v\n", err)
		return nil, err
	}

	return &user, nil
}

func (s *PostgresStore) PlaceOrder(ctx context.Context, userID int, itemID int, quantityToBuy int) error {

	transaction, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}

	defer transaction.Rollback(ctx)

	//lock
	var currentStock int
	query := `SELECT stock FROM items WHERE id = $1 FOR UPDATE`

	err = transaction.QueryRow(ctx, query, itemID).Scan(&currentStock)
	if err != nil {
		return fmt.Errorf("failed to read item stock: %w", err)
	}

	if currentStock < quantityToBuy {
		return fmt.Errorf("insufficient stock: only %d items left", currentStock)
	}

	// deducting the stock
	updateQuery := `UPDATE items SET stock = stock - $1 WHERE id = $2`
	_, err = transaction.Exec(ctx, updateQuery, quantityToBuy, itemID)
	if err != nil {
		return fmt.Errorf("failed to update stock: %w", err)
	}

	if err := transaction.Commit(ctx); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (s *PostgresStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	query := `SELECT id, username, password_hash, created_at FROM users WHERE username = $1`
	err := s.pool.QueryRow(ctx, query, username).Scan(&user.ID, &user.Username, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	query := `INSERT INTO refresh_tokens (token, user_id, expires_at, revoked) VALUES ($1, $2, $3, $4)`
	_, err := s.pool.Exec(ctx, query, token.Token, token.UserID, token.ExpiresAt, token.Revoked)
	return err
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var rt models.RefreshToken
	query := `SELECT token, user_id, expires_at, revoked FROM refresh_tokens WHERE token = $1`
	err := s.pool.QueryRow(ctx, query, token).Scan(&rt.Token, &rt.UserID, &rt.ExpiresAt, &rt.Revoked)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, token string) error {
	query := `UPDATE refresh_tokens SET revoked = true WHERE token = $1`
	_, err := s.pool.Exec(ctx, query, token)
	return err
}
