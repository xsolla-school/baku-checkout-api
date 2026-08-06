package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool // Change from conn *pgx.Conn
}

// NewPostgresStore creates a Store pre-loaded with seed data.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

// StartGarbageCollector runs continuously in the background to delete expired DB records
func (s *PostgresStore) StartGarbageCollector(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	q := Query{DBTX: s.pool}

	for {
		select {
		case <-ctx.Done():
			return // Stop the goroutine if the app shuts down
		case <-ticker.C:
			// Actively wipe the database of expired rows
			q.DeleteExpiredCarts(ctx)
			q.DeleteExpiredIdempotencyKeys(ctx)
		}
	}
}

// GetItems returns all available items.
func (s *PostgresStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	q := Query{DBTX: s.pool}
	rows, err := q.GetItems(ctx)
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
func (s *PostgresStore) GetItem(ctx context.Context, id int) *models.Item {
	var item models.Item
	q := Query{DBTX: s.pool}
	err := q.GetItemByID(ctx, id).Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt)

	if err != nil {
		return nil // If the item doesn't exist, return nil just like the map did
	}

	return &item
}

func (s *PostgresStore) GetItemsByIDs(ctx context.Context, ids []int) ([]*models.Item, error) {
	if len(ids) == 0 {
		return []*models.Item{}, nil
	}

	q := Query{DBTX: s.pool}
	rows, err := q.GetItemsByIDs(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch items by ids: %w", err)
	}
	defer rows.Close()

	var items []*models.Item
	for rows.Next() {
		var item models.Item
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Price, &item.Stock, &item.CreatedAt); err == nil {
			items = append(items, &item)
		}
	}

	return items, nil
}

func (s *PostgresStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order {
	// Start the Transaction (BEGIN)
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		fmt.Printf("failed to begin transaction: %v\n", err)
		return nil
	}

	// If the function returns early for ANY reason, Postgres undoes everything.
	defer tx.Rollback(ctx)

	q := Query{DBTX: tx}

	// Sort items by ItemID to prevent transaction deadlocks when locking multiple rows
	sort.Slice(items, func(i, j int) bool {
		return items[i].ItemID < items[j].ItemID
	})

	if status == "paid" {
		for _, item := range items {
			var current models.Item // GetItemByIDForUpdate fetches the full row in query.go

			// lock the row
			err := q.GetItemByIDForUpdate(ctx, item.ItemID).Scan(&current.ID, &current.Name, &current.Description, &current.Price, &current.Stock, &current.CreatedAt)
			if err != nil {
				fmt.Printf("failed to select stock for item %d: %v\n", item.ItemID, err)
				return nil
			}

			if current.Stock < item.Quantity {
				fmt.Printf("not enough stock for item %d: requested %d, available %d\n", item.ItemID, item.Quantity, current.Stock)
				return nil
			}

			// deduct stock safely
			_, err = q.DecrementItemStock(ctx, item.ItemID, item.Quantity)
			if err != nil {
				fmt.Printf("failed to update stock for item %d: %v\n", item.ItemID, err)
				return nil
			}
		}
	}

	var orderID int
	err = q.InsertOrderReturning(ctx, userID, total, status).Scan(&orderID)
	if err != nil {
		fmt.Printf("failed to insert order: %v\n", err)
		return nil
	}

	for _, item := range items {
		// Note: query.go expects the table to be named line_items here
		_, err = q.InsertLineItem(ctx, orderID, item.ItemID, item.Price, item.Quantity)
		if err != nil {
			fmt.Printf("failed to insert line item for item %d: %v\n", item.ItemID, err)
			return nil
		}
	}

	// COMMIT the transaction. Only now does the database save the changes permanently.
	err = tx.Commit(ctx)
	if err != nil {
		fmt.Printf("failed to commit transaction: %v\n", err)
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
func (s *PostgresStore) GetOrdersByUserID(ctx context.Context, userID int) []*models.Order {
	q := Query{DBTX: s.pool}

	// Fetch ALL orders and ALL their items in a single query
	rows, err := q.GetOrdersWithItemsByUserID(ctx, userID)
	if err != nil {
		fmt.Printf("failed to fetch orders for user %d: %v\n", userID, err)
		return nil
	}
	defer rows.Close()

	// Use a map to group the items together by Order ID
	orderMap := make(map[int]*models.Order)

	// Keep track of the order of IDs so we maintain the "ORDER BY id DESC" sorting
	var orderIDs []int

	for rows.Next() {
		var orderID, oUserID, total, itemID, quantity, price int
		var status string

		err := rows.Scan(&orderID, &oUserID, &total, &status, &itemID, &quantity, &price)
		if err != nil {
			fmt.Printf("failed to scan joined order row: %v\n", err)
			continue
		}

		// If this is the first time we've seen this orderID, initialize it in the map
		if _, exists := orderMap[orderID]; !exists {
			orderMap[orderID] = &models.Order{
				ID:     orderID,
				UserID: oUserID,
				Total:  total,
				Status: status,
				Items:  []models.LineItem{},
			}
			orderIDs = append(orderIDs, orderID) // Record the ID to preserve order
		}

		// Append the line item to the correct order in the map
		orderMap[orderID].Items = append(orderMap[orderID].Items, models.LineItem{
			ItemID:   itemID,
			Quantity: quantity,
			Price:    price,
		})
	}

	// Reconstruct the final slice using our preserved sorting order
	var orders []*models.Order
	for _, id := range orderIDs {
		orders = append(orders, orderMap[id])
	}

	return orders
} // Previously, if a user had 50 past orders, the system would hit PostgreSQL 51 times. With this refactor, it hits PostgreSQL exactly 1 time.

func (s *PostgresStore) CreateUserCart(ctx context.Context, cart *models.Cart) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		fmt.Printf("failed to begin cart transaction: %v\n", err)
		return
	}
	defer tx.Rollback(ctx)

	q := Query{DBTX: tx}

	// insert the main cart record
	_, err = q.InsertCart(ctx, cart.ID, cart.UserID, time.Now())
	if err != nil {
		fmt.Printf("failed to insert cart: %v\n", err)
		return
	}

	// insert all items into cart_items
	for _, item := range cart.Items {
		_, err = q.InsertCartItem(ctx, cart.ID, item.ItemID, item.Quantity)
		if err != nil {
			fmt.Printf("failed to insert cart item: %v\n", err)
			return
		}
	}
	tx.Commit(ctx)
}

// GetUserCart retrieves the cart and checks for TTL expiration
func (s *PostgresStore) GetUserCart(ctx context.Context, userID int) *models.Cart {
	cart := &models.Cart{UserID: userID}

	q := Query{DBTX: s.pool}

	// fetch the cart for the specific user
	err := q.GetCartMetadataByUserID(ctx, userID).Scan(&cart.ID, &cart.UpdatedAt)
	if err != nil {
		return nil // cart doesn't exist
	}

	if time.Since(cart.UpdatedAt) > 30*time.Minute {
		s.DeleteCart(ctx, userID)
		return nil
	}

	q.UpdateCartTTL(ctx, cart.ID)

	// Join with the items table so we get the current price as well
	rows, err := q.GetCartItemsWithPrices(ctx, cart.ID)

	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var item models.LineItem
			if rows.Scan(&item.ItemID, &item.Quantity, &item.Price) == nil {
				cart.Items = append(cart.Items, item)
			}
		}
	}

	return cart

}

// DeleteCart wipes the cart out completely (CASCADE handles the items)
func (s *PostgresStore) DeleteCart(ctx context.Context, userID int) {
	q := Query{DBTX: s.pool}
	q.DeleteCartByUserID(ctx, userID)
}

// UpdateCartItemQuantity updates the quantity and refreshes the cart TTL
func (s *PostgresStore) UpdateCartItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	var cartID string
	q := Query{DBTX: s.pool}

	err := q.GetCartIDByUserID(ctx, userID).Scan(&cartID)
	if err != nil {
		return nil, fmt.Errorf("cart not found")
	}

	res, err := q.UpdateCartItemQty(ctx, quantity, cartID, itemID)
	if err != nil || res.RowsAffected() == 0 {
		return nil, fmt.Errorf("item not found in cart")
	}

	q.UpdateCartTTL(ctx, cartID)

	return s.GetUserCart(ctx, userID), nil
}

func (s *PostgresStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	var cartID string
	q := Query{DBTX: s.pool}

	err := q.GetCartIDByUserID(ctx, userID).Scan(&cartID)
	if err != nil {
		return false, fmt.Errorf("cart not found")
	}

	res, err := q.DeleteCartItem(ctx, cartID, itemID)
	if err != nil || res.RowsAffected() == 0 {
		return false, fmt.Errorf("item not found in cart")
	}

	// check if the cart is completely empty now
	var count int
	err = q.CountCartItems(ctx, cartID).Scan(&count)
	if err != nil {
		return false, fmt.Errorf("failed to count cart items")
	}

	if count == 0 {
		s.DeleteCart(ctx, userID)
		return true, nil // True means the cart was deleted
	}

	// Otherwise, just refresh the TTL
	q.UpdateCartTTL(ctx, cartID)

	return false, nil
}

// GetIdempotencyRecord fetches a previously saved response for duplicate requests
func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) *models.IdempotencyRecord {
	record := &models.IdempotencyRecord{}
	q := Query{DBTX: s.pool}

	// fetch the record
	err := q.GetIdempotencyRecord(ctx, key).Scan(&record.ResponseCode, &record.ResponseBody, &record.RequestBody, &record.CreatedAt)
	if err != nil {
		return nil // record doesn't exist
	}

	if time.Since(record.CreatedAt) > 24*time.Hour {
		// If the record is older than 24 hours, we consider it expired and delete it.
		q.DeleteExpiredIdempotencyKeys(ctx)
		return nil
	}

	return record
}

// SaveIdempotencyRecord updates the pending reservation with the final API response
func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) {
	q := Query{DBTX: s.pool}
	// Update the placeholder row we created during ReserveIdempotencyKey
	_, err := q.UpdateIdempotencyRecord(ctx, record.ResponseCode, record.ResponseBody, record.RequestBody, key)

	if err != nil {
		fmt.Printf("failed to save idempotency record: %v\n", err)
	}
}

// ReserveIdempotencyKey acts as a distributed lock. It tries to insert a pending record.
func (s *PostgresStore) ReserveIdempotencyKey(ctx context.Context, key string) bool {
	// Try to reserve the key. If it already exists, Postgres throws a unique constraint error.
	q := Query{DBTX: s.pool}
	_, err := q.InsertIdempotencyKey(ctx, key)

	// If err == nil, we successfully reserved it! If there's an error, someone else beat us to it.
	return err == nil
}

// CreateUser inserts a new user into the database
func (s *PostgresStore) CreateUser(ctx context.Context, email, password string) error {
	// Insert the user. If the email already exists, Postgres will return an error due to the UNIQUE constraint.
	q := Query{DBTX: s.pool}
	_, err := q.InsertUser(ctx, email, []byte(password))
	return err
}

func (s *PostgresStore) FindUserByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User

	q := Query{DBTX: s.pool}
	err := q.GetUserByEmail(ctx, email).Scan(&user.ID, &user.Email, &user.Hash)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *PostgresStore) SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	q := Query{DBTX: s.pool}
	_, err := q.InsertRefreshToken(ctx, token, userID, expiresAt)
	return err
}

func (s *PostgresStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	var rt models.RefreshToken
	q := Query{DBTX: s.pool}
	err := q.GetRefreshToken(ctx, token).Scan(&rt.Token, &rt.UserID, &rt.ExpiresAt, &rt.IsActive)
	if err != nil {
		return nil, err
	}
	return &rt, nil
}

func (s *PostgresStore) RevokeRefreshToken(ctx context.Context, token string) error {
	q := Query{DBTX: s.pool}
	_, err := q.RevokeRefreshToken(ctx, token)
	return err
}
