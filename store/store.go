package store

import (
	"checkout-api/models"
	"database/sql"
	"fmt"
	"time"

)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

// CHANGED: Store no longer holds maps + a mutex (that WAS our in-memory database).
// It now holds a single *sql.DB — a connection pool to real Postgres.
// REMOVED: the sync.Mutex — Postgres itself safely handles concurrent access,
// we don't need to hand-roll locking around in-memory maps anymore.
type Store struct {
	db *sql.DB
}

// CHANGED: NewStore now takes the *sql.DB connection (created in main.go) instead
// of taking nothing and building empty maps itself.
// REMOVED: the hardcoded Laptop/Mouse/Keyboard seed data that used to live here.
// MOVED TO: db/migrations/<timestamp>_seed_items.sql — seed data belongs in a
// migration now, not in Go code, so it's tracked/versioned the same way schema is.
func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// CONVERTED to SQL: was `store.mu.Lock(); range over store.Items map`.
// Now runs a real SELECT against the items table and scans each row into
// a models.Item. This is the first fully-converted method — the pattern here
// (Query → defer rows.Close() → loop rows.Next() → Scan) is the same pattern
// every future read method will follow.
func (store *Store) GetItems() []*models.Item {
	rows, err := store.db.Query(
		`SELECT id, name, description, category, price, stock_size FROM items`,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	items := make([]*models.Item, 0)
	for rows.Next() {
		item := &models.Item{}
		err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Category, &item.Price, &item.StockSize)
		if err != nil {
			return nil
		}
		items = append(items, item)
	}

	return items
	//this functions returns all items
}


//! This function returns in postman item by ID
//* in POSTMAN working endpoint for this is GET localhost:8080/items/1
func (store *Store) GetItem(id int) *models.Item {
	item := &models.Item{}
	err := store.db.QueryRow(
		`SELECT id, name, description, category, price, stock_size FROM items WHERE id = $1`,
		id,
	).Scan(&item.ID, &item.Name, &item.Description, &item.Category, &item.Price, &item.StockSize)

	if err != nil {
		return nil
	}

	return item
	// but this function returns only one item and finds them by id
}

//! This function creates order in database and returns order with ID
//* in POSTMAN working endpoint for this is POST localhost:8080/orders
func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status string) *models.Order {

	tx, err := store.db.Begin()
	if err != nil {
		return nil
	}
	defer tx.Rollback()

	order := &models.Order{
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}

	err = tx.QueryRow(
		`INSERT INTO orders (user_id, total_price, status) VALUES ($1, $2, $3) RETURNING id`,
		userID, total, status,
	).Scan(&order.ID)
	if err != nil {
		return nil
	}

	for _, item := range items {
		_, err = tx.Exec(
			`INSERT INTO order_items (order_id, item_id, quantity, price) VALUES ($1, $2, $3, $4)`,
			order.ID, item.ItemID, item.Quantity, item.Price,
		)
		if err != nil {
			return nil
		}
	}

	if err := tx.Commit(); err != nil {
		return nil
	}

	return order
	//  but NextOrderId is not returned here, it is stored
}

//! This function returns all orders done by spesific user
//* in POSTMAN working endpoint for this is GET localhost:8080/users/1/orders it is kinda JOIN query, it joins orders and order_items tables and returns all orders done by spesific user
func (store *Store) GetUserOrders(id int) []*models.Order { // So now we can see all orders done by spesific user
	rows, err := store.db.Query(
		`SELECT o.id, o.user_id, o.total_price, o.status, oi.item_id, oi.quantity, oi.price
		 FROM orders o
		 JOIN order_items oi ON oi.order_id = o.id
		 WHERE o.user_id = $1
		 ORDER BY o.id`,
		id,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	ordersByID := make(map[int]*models.Order)
	orderList := make([]*models.Order, 0)

	for rows.Next() {
		var orderID, userID, totalPrice int
		var status string
		var lineItem models.LineItem

		err := rows.Scan(&orderID, &userID, &totalPrice, &status, &lineItem.ItemID, &lineItem.Quantity, &lineItem.Price)
		if err != nil {
			return nil
		}

		order, exists := ordersByID[orderID]
		if !exists {
			order = &models.Order{
				ID:         orderID,
				UserID:     userID,
				TotalPrice: totalPrice,
				Status:     status,
				Items:      []models.LineItem{},
			}
			ordersByID[orderID] = order
			orderList = append(orderList, order)
		}

		order.Items = append(order.Items, lineItem)
	}

	return orderList
}

//Cart and Idempotency methods

//! This function returns cart by user ID
//* in POSTMAN working endpoint for this is GET localhost:8080/user/cart/items/1
func (store *Store) GetCart(userID int) *models.Cart {
	rows, err := store.db.Query(
		`SELECT c.user_id, c.updated_at, ci.item_id, ci.quantity
		 FROM carts c
		 JOIN cart_items ci ON ci.cart_id = c.id
		 WHERE c.user_id = $1 AND c.updated_at > now() - interval '30 minutes'`,
		userID,
	)
	if err != nil {
		return nil
	}
	defer rows.Close()

	var cart *models.Cart

	for rows.Next() {
		var cartItem models.CartItem

		if cart == nil {
			cart = &models.Cart{UserID: userID, Items: []models.CartItem{}}
		}

		err := rows.Scan(&cart.UserID, &cart.UpdatedAt, &cartItem.ItemID, &cartItem.Quantity)
		if err != nil {
			return nil
		}

		cart.Items = append(cart.Items, cartItem)
	}

	return cart
	//! the 30 minute TTL is still active and moved into SQL 
}

//! This function updates cart item in database and returns updated cart, in case if cart doesn't exist it creates new cart and adds item to it
//* in POSTMAN working endpoint for this is PATCH localhost:8080/user/cart/items/1
func (store *Store) UpdateCartItem(userID, itemID, quantity int) *models.Cart {
	tx, err := store.db.Begin()
	if err != nil {
		return nil
	}
	defer tx.Rollback()

	var cartID int
	err = tx.QueryRow(
		`INSERT INTO carts (user_id) VALUES ($1)
		 ON CONFLICT (user_id) DO UPDATE SET updated_at = now()
		 RETURNING id`,
		userID,
	).Scan(&cartID)
	if err != nil {
		return nil
	}

	_, err = tx.Exec(
		`INSERT INTO cart_items (cart_id, item_id, quantity) VALUES ($1, $2, $3)
		 ON CONFLICT (cart_id, item_id) DO UPDATE SET quantity = $3`,
		cartID, itemID, quantity,
	)
	if err != nil {
		return nil
	}

	if err := tx.Commit(); err != nil {
		return nil
	}

	return store.GetCart(userID)
}

//! This function removes cart item by user ID and item ID, returns true if item was removed, false if item was not found, and also returns true if cart was deleted (no items left), false otherwise
//* in POSTMAN working endpoint for this is DELETE localhost:8080/user/cart/items/1
func (store *Store) RemoveCartItem(userID, itemID int) (bool, bool) {
	tx, err := store.db.Begin()
	if err != nil {
		return false, false
	}
	defer tx.Rollback()

	var cartID int
	err = tx.QueryRow(`SELECT id FROM carts WHERE user_id = $1`, userID).Scan(&cartID)
	if err != nil {
		return false, false
	}

	result, err := tx.Exec(`DELETE FROM cart_items WHERE cart_id = $1 AND item_id = $2`, cartID, itemID)
	if err != nil {
		return false, false
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil || rowsAffected == 0 {
		return false, false
	}

	var remaining int
	err = tx.QueryRow(`SELECT count(*) FROM cart_items WHERE cart_id = $1`, cartID).Scan(&remaining)
	if err != nil {
		return false, false
	}

	cartDeleted := false
	if remaining == 0 {
		_, err = tx.Exec(`DELETE FROM carts WHERE id = $1`, cartID)
		if err != nil {
			return false, false
		}
		cartDeleted = true
	} else {
		tx.Exec(`UPDATE carts SET updated_at = now() WHERE id = $1`, cartID)
	}

	if err := tx.Commit(); err != nil {
		return false, false
	}

	return true, cartDeleted
}
//! This function clears cart by user ID
//* in POSTMAN working endpoint for this is DELETE localhost:8080/user/cart/items/1
//* if cart is already empty it returns false, if cart is cleared it returns true
func (store *Store) ClearCart(userID int) {
	store.db.Exec(`DELETE FROM carts WHERE user_id = $1`, userID)
}

//! This function returns idempotency record by key
//* in POSTMAN working endpoint for this is GET localhost:8080/idempotency-records/1
func (store *Store) GetIdempotencyRecord(key string) (models.IdempotencyRecord, bool) {
	rec := models.IdempotencyRecord{}
	err := store.db.QueryRow(
		`SELECT request_body, status_code, response, created_at
		 FROM idempotency_records
		 WHERE key = $1 AND created_at > now() - interval '24 hours'`,
		key,
	).Scan(&rec.RequestBody, &rec.StatusCode, &rec.Response, &rec.CreatedAt)

	if err != nil {
		return models.IdempotencyRecord{}, false
	}

	return rec, true
}

//! This function saves idempotency record in database
//* in POSTMAN working endpoint for this is POST localhost:8080/idempotency-records/1
func (store *Store) SaveIdempotencyRecord(key string, reqBody string, statusCode int, response []byte) {
	store.db.Exec(
		`INSERT INTO idempotency_records (key, request_body, status_code, response)
		 VALUES ($1, $2, $3, $4)
		 ON CONFLICT (key) DO UPDATE
		 SET request_body = $2, status_code = $3, response = $4, created_at = now()`,
		key, reqBody, statusCode, response,
	)
}

//! This function creates user in database and returns user with ID
//* in POSTMAN working endpoint for this is POST localhost:8080/users
func (store *Store) CreateUser(username, passwordHash string) (*models.User, error) {
	user := &models.User{}
	err := store.db.QueryRow(
		`INSERT INTO users (username, password_hash) VALUES ($1, $2)
		 RETURNING id, username, created_at`,
		username, passwordHash,
	).Scan(&user.ID, &user.Username, &user.CreatedAt)

	if err != nil {
		return nil, err
	}

	return user, nil
}


//* DecrementStockUnsafe demonstrates the race condition: it reads the current
//* stock, then writes the new value back as a separate step. 
func (store *Store) DecrementStockUnsafe(itemID, quantity int) error {
	var stock int
	err := store.db.QueryRow(`SELECT stock_size FROM items WHERE id = $1`, itemID).Scan(&stock)
	if err != nil {
		return err
	}

	if stock < quantity {
		return fmt.Errorf("insufficient stock")
	}

	time.Sleep(50 * time.Millisecond) // artificially widen the race window

	_, err = store.db.Exec(`UPDATE items SET stock_size = stock_size - $1 WHERE id = $2`, quantity, itemID)
	return err
}

//* DecrementStockSafe fixes the race using SELECT ... FOR UPDATE.
func (store *Store) DecrementStockSafe(itemID, quantity int) error {
	tx, err := store.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	var stock int
	err = tx.QueryRow(`SELECT stock_size FROM items WHERE id = $1 FOR UPDATE`, itemID).Scan(&stock)
	if err != nil {
		return err
	}

	if stock < quantity {
		return fmt.Errorf("insufficient stock")
	}

	time.Sleep(50 * time.Millisecond) // same artificial delay, to prove the lock — not the timing — is what fixes it

	_, err = tx.Exec(`UPDATE items SET stock_size = stock_size - $1 WHERE id = $2`, quantity, itemID)
	if err != nil {
		return err
	}

	return tx.Commit()
}