package store

import (
	"checkout-api/models"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

type Store struct {
	db             *sql.DB
	mu             sync.RWMutex
	Items          map[int]*models.Item
	Orders         map[int]*models.Order
	Carts          map[int]*models.Cart
	IdempotencyMap map[string]*models.IdempotencyRecord
	NextOrderId    int
}

func NewStore(db *sql.DB) *Store {
	store := &Store{
		db:             db,
		Items:          make(map[int]*models.Item),
		Orders:         make(map[int]*models.Order),
		Carts:          make(map[int]*models.Cart),
		IdempotencyMap: make(map[string]*models.IdempotencyRecord),
		NextOrderId:    1,
	}

	return store
}

func (store *Store) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
	store.mu.Lock()
	defer store.mu.Unlock()

	rec, exists := store.IdempotencyMap[key]
	if !exists {
		return nil
	}

	if time.Since(rec.CreatedAt) > 24*time.Hour {
		delete(store.IdempotencyMap, key)
		return nil
	}

	return rec
}

func (store *Store) SaveIdempotencyRecord(key string, statusCode int, body []byte) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if store.IdempotencyMap == nil {
		store.IdempotencyMap = make(map[string]*models.IdempotencyRecord)
	}

	store.IdempotencyMap[key] = &models.IdempotencyRecord{
		StatusCode:   statusCode,
		ResponseBody: body,
		CreatedAt:    time.Now(),
	}
}

func (store *Store) GetItems() []*models.Item {
	query := `SELECT id, name, category, description, price, stock_size FROM items`
	rows, err := store.db.Query(query)
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}
	defer rows.Close()
	items := make([]*models.Item, 0, len(store.Items))
	for rows.Next() {
		item := &models.Item{}
		err := rows.Scan(
			&item.ID,
			&item.Name,
			&item.Category,
			&item.Description,
			&item.Price,
			&item.StockSize,
		)
		if err != nil {
			continue
		}
		items = append(items, item)
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	query := `SELECT id, name, category, description, price, stock_size FROM items WHERE id = $1`

	item := &models.Item{}
	err := store.db.QueryRow(query, id).Scan(
		&item.ID,
		&item.Name,
		&item.Category,
		&item.Description,
		&item.Price,
		&item.StockSize,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return nil
	}

	return item
}
func (store *Store) UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error) {
	var itemPrice, stockSize int
	err := store.db.QueryRow(`SELECT price, stock_size FROM items WHERE id = $1`, itemID).Scan(&itemPrice, &stockSize)
	if err == sql.ErrNoRows {
		return nil, 404, fmt.Errorf("item not found")
	} else if err != nil {
		return nil, 500, fmt.Errorf("database error: %v", err)
	}

	if stockSize < quantity {
		return nil, 400, fmt.Errorf("insufficient stock")
	}

	tx, err := store.db.Begin()
	if err != nil {
		return nil, 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	var updatedAt time.Time
	err = tx.QueryRow(`SELECT updated_at FROM carts WHERE user_id = $1`, userID).Scan(&updatedAt)

	if err == nil {
		if time.Since(updatedAt) > 30*time.Minute {
			_, _ = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID)
			_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
		} else {
			_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
		}
	} else if err == sql.ErrNoRows {
		_, err = tx.Exec(`INSERT INTO carts (user_id, updated_at) VALUES ($1, NOW())`, userID)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to create cart: %v", err)
		}
	} else {
		return nil, 500, fmt.Errorf("failed to fetch cart: %v", err)
	}

	if quantity <= 0 {
		_, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2`, userID, itemID)
	} else {
		upsertQuery := `
          INSERT INTO cart_items (user_id, item_id, quantity)
          VALUES ($1, $2, $3)
          ON CONFLICT (user_id, item_id) 
          DO UPDATE SET quantity = EXCLUDED.quantity`
		_, err = tx.Exec(upsertQuery, userID, itemID, quantity)
	}
	if err != nil {
		return nil, 500, fmt.Errorf("failed to update cart item: %v", err)
	}

	rows, err := tx.Query(`
       SELECT ci.item_id, ci.quantity, i.price 
       FROM cart_items ci
       JOIN items i ON ci.item_id = i.id
       WHERE ci.user_id = $1`, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch updated cart: %v", err)
	}
	defer rows.Close()

	cartItems := make([]models.LineItem, 0)
	for rows.Next() {
		var line models.LineItem
		if err := rows.Scan(&line.ItemID, &line.Quantity, &line.Price); err == nil {
			cartItems = append(cartItems, line)
		}
	}

	if err := tx.Commit(); err != nil {
		return nil, 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &models.Cart{
		UserID:    userID,
		Items:     cartItems,
		UpdatedAt: time.Now(),
	}, 200, nil
}

func (store *Store) RemoveCartItem(userID int, itemID int) (int, error) {
	tx, err := store.db.Begin()
	if err != nil {
		return 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	var updatedAt time.Time
	err = tx.QueryRow(`SELECT updated_at FROM carts WHERE user_id = $1`, userID).Scan(&updatedAt)
	if err == sql.ErrNoRows {
		return 404, fmt.Errorf("cart not found")
	} else if err != nil {
		return 500, fmt.Errorf("failed to query cart: %v", err)
	}

	if time.Since(updatedAt) > 30*time.Minute {
		_, _ = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID)
		_ = tx.Commit()
		return 404, fmt.Errorf("cart expired due to inactivity")
	}

	res, err := tx.Exec(`DELETE FROM cart_items WHERE user_id = $1 AND item_id = $2`, userID, itemID)
	if err != nil {
		return 500, fmt.Errorf("failed to remove item: %v", err)
	}

	rowsAffected, _ := res.RowsAffected()
	if rowsAffected == 0 {
		return 404, fmt.Errorf("item not found in cart")
	}

	var remainingCount int
	_ = tx.QueryRow(`SELECT COUNT(*) FROM cart_items WHERE user_id = $1`, userID).Scan(&remainingCount)

	if remainingCount == 0 {
		_, _ = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID)
	} else {
		_, _ = tx.Exec(`UPDATE carts SET updated_at = NOW() WHERE user_id = $1`, userID)
	}

	if err := tx.Commit(); err != nil {
		return 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return 204, nil
}

func (store *Store) PlaceUserOrder(userID int) (*models.Order, int, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, exists := store.Carts[userID]
	if !exists {
		return nil, 400, fmt.Errorf("cart is empty")
	}

	if time.Since(cart.UpdatedAt) > 30*time.Minute {
		delete(store.Carts, userID)
		return nil, 400, fmt.Errorf("cart expired due to inactivity")
	}

	if len(cart.Items) == 0 {
		return nil, 400, fmt.Errorf("cart is empty")
	}

	totalPrice := 0
	for _, line := range cart.Items {
		item, itemExists := store.Items[line.ItemID]
		if !itemExists {
			return nil, 400, fmt.Errorf("item %d not found", line.ItemID)
		}
		if item.StockSize < line.Quantity {
			return nil, 400, fmt.Errorf("insufficient stock for item %s", item.Name)
		}
		totalPrice += line.Price * line.Quantity
	}

	for _, line := range cart.Items {
		store.Items[line.ItemID].StockSize -= line.Quantity
	}

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      cart.Items,
		TotalPrice: totalPrice,
		Status:     "paid",
	}

	store.Orders[store.NextOrderId] = order
	store.NextOrderId++

	delete(store.Carts, userID)

	return order, 201, nil
}

func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	store.mu.Lock()
	defer store.mu.Unlock()

	for _, line := range items {
		if storeItem, exists := store.Items[line.ItemID]; exists {
			storeItem.StockSize -= line.Quantity
		}
	}

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}

	store.Orders[store.NextOrderId] = order
	store.NextOrderId++

	return order
}

func (store *Store) GetOrders(userID int) []*models.Order {
	store.mu.RLock()
	defer store.mu.RUnlock()

	var orders []*models.Order
	for _, order := range store.Orders {
		if order.UserID == userID {
			orderCopy := *order
			orders = append(orders, &orderCopy)
		}
	}

	return orders
}

func (store *Store) CreateUser(username, email, password string) (*models.User, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	query := `
       INSERT INTO users (username, email, password_hash)
       VALUES ($1, $2, $3)
       RETURNING id, username, email`

	user := &models.User{}
	err = store.db.QueryRow(query, username, email, string(hashedPassword)).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func (store *Store) GetUserByEmail(email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash FROM users WHERE email = $1`

	user := &models.User{}
	err := store.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Username,
		&user.Email,
		&user.PasswordHash,
	)
	if err != nil {
		return nil, err
	}

	return user, nil
}
