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
	tx, err := store.db.Begin()
	if err != nil {
		return nil, 500, fmt.Errorf("failed to start transaction: %v", err)
	}
	defer tx.Rollback()

	rows, err := tx.Query(`
       SELECT ci.item_id, ci.quantity, i.price, i.stock_size 
       FROM cart_items ci
       JOIN items i ON ci.item_id = i.id
       WHERE ci.user_id = $1`, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch cart items: %v", err)
	}

	type cartRow struct {
		itemID    int
		quantity  int
		price     int
		stockSize int
	}

	var cartItems []cartRow
	for rows.Next() {
		var item cartRow
		if err := rows.Scan(&item.itemID, &item.quantity, &item.price, &item.stockSize); err != nil {
			rows.Close()
			return nil, 500, fmt.Errorf("failed to scan cart row: %v", err)
		}
		cartItems = append(cartItems, item)
	}
	rows.Close()

	if len(cartItems) == 0 {
		return nil, 400, fmt.Errorf("cart is empty")
	}

	totalPrice := 0
	for _, item := range cartItems {
		if item.stockSize < item.quantity {
			return nil, 400, fmt.Errorf("insufficient stock for item ID %d", item.itemID)
		}
		totalPrice += item.price * item.quantity
	}

	var orderID int
	err = tx.QueryRow(`
       INSERT INTO orders (user_id, total_price, status)
       VALUES ($1, $2, $3)
       RETURNING id`, userID, totalPrice, "completed").Scan(&orderID)

	if err != nil {
		return nil, 500, fmt.Errorf("failed to insert order: %v", err)
	}

	orderItems := make([]models.LineItem, 0, len(cartItems))
	for _, item := range cartItems {
		_, err = tx.Exec(`
          INSERT INTO order_items (order_id, item_id, quantity, price)
          VALUES ($1, $2, $3, $4)`, orderID, item.itemID, item.quantity, item.price)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to insert order item: %v", err)
		}

		_, err = tx.Exec(`
          UPDATE items 
          SET stock_size = stock_size - $1 
          WHERE id = $2`, item.quantity, item.itemID)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to update stock: %v", err)
		}

		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.itemID,
			Quantity: item.quantity,
			Price:    item.price,
		})
	}

	if _, err = tx.Exec(`DELETE FROM cart_items WHERE user_id = $1`, userID); err != nil {
		return nil, 500, fmt.Errorf("failed to clear cart_items: %v", err)
	}
	if _, err = tx.Exec(`DELETE FROM carts WHERE user_id = $1`, userID); err != nil {
		return nil, 500, fmt.Errorf("failed to clear carts: %v", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, 500, fmt.Errorf("failed to commit transaction: %v", err)
	}

	return &models.Order{
		ID:         orderID,
		UserID:     userID,
		TotalPrice: totalPrice,
		Status:     "completed",
		CreatedAt:  time.Now(),
		Items:      orderItems,
	}, 201, nil
}

func (store *Store) GetUserOrders(userID int) ([]*models.Order, int, error) {
	query := `
       SELECT 
          o.id, 
          o.user_id, 
          o.total_price, 
          o.status, 
          COALESCE(oi.item_id, 0), 
          COALESCE(oi.quantity, 0), 
          COALESCE(oi.price, 0)
       FROM orders o
       LEFT JOIN order_items oi ON o.id = oi.order_id
       WHERE o.user_id = $1
       ORDER BY o.id DESC`

	rows, err := store.db.Query(query, userID)
	if err != nil {
		return nil, 500, fmt.Errorf("failed to fetch user orders: %v", err)
	}
	defer rows.Close()

	orderMap := make(map[int]*models.Order)
	orderIDs := make([]int, 0)

	for rows.Next() {
		var orderID, uID, totalPrice, itemID, quantity, price int
		var status string

		err := rows.Scan(&orderID, &uID, &totalPrice, &status, &itemID, &quantity, &price)
		if err != nil {
			return nil, 500, fmt.Errorf("failed to scan order row: %v", err)
		}

		order, exists := orderMap[orderID]
		if !exists {
			order = &models.Order{
				ID:         orderID,
				UserID:     uID,
				TotalPrice: totalPrice,
				Status:     status,
				CreatedAt:  time.Now(),
				Items:      make([]models.LineItem, 0),
			}
			orderMap[orderID] = order
			orderIDs = append(orderIDs, orderID)
		}

		if itemID > 0 {
			order.Items = append(order.Items, models.LineItem{
				ItemID:   itemID,
				Quantity: quantity,
				Price:    price,
			})
		}
	}

	if err := rows.Err(); err != nil {
		return nil, 500, fmt.Errorf("error reading order rows: %v", err)
	}

	// ✅ Return slice of pointers []*models.Order
	orders := make([]*models.Order, 0, len(orderIDs))
	for _, id := range orderIDs {
		orders = append(orders, orderMap[id])
	}

	return orders, 200, nil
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
