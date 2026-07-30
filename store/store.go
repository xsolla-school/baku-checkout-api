package store

import (
	"checkout-api/models"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items          map[int]*models.Item
	Orders         map[int]*models.Order
	Users          map[int]*models.User
	NextOrderId    int
	Carts          map[int]*models.Cart
	IdempotencyKey map[string]*models.IdempotencyRecord
}

func NewStore() *Store {
	store := &Store{
		Items:          make(map[int]*models.Item),
		Orders:         make(map[int]*models.Order),
		Users:          make(map[int]*models.User),
		NextOrderId:    1,
		Carts:          make(map[int]*models.Cart),
		IdempotencyKey: make(map[string]*models.IdempotencyRecord),
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Laptop Bag",
		Description: "Laptop bag",
		Price:       23000,
		StockSize:   70,
		Category:    "accessories",
	}
	store.Users[1] = &models.User{
		ID:    1,
		Name:  "Alice",
		Email: "alice@gmail.com",
	}

	store.Users[2] = &models.User{
		ID:    2,
		Name:  "John",
		Email: "john@gmail.com",
	}

	return store
}

func (store *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	item := store.Items[id]
	return item
}

func (store *Store) GetUser(id int) *models.User {
	user := store.Users[id]
	return user
}

func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}
	store.Orders[order.ID] = order
	store.NextOrderId += 1
	return order
}

func (store *Store) GetOrdersByUser(userID int) []*models.Order {
	orders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) CreateUserCart(cart *models.Cart) {
	store.Carts[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	cart := store.Carts[userID]

	if cart == nil {
		return nil
	}

	if time.Since(cart.LastActivity) > 30*time.Minute {
		delete(store.Carts, userID)
		return nil
	}

	return cart
}

func (store *Store) UpdateCartItem(userID int, itemID int, quantity int) *models.Cart {
	cart := store.Carts[userID]
	if cart == nil {
		return nil
	}
	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			cart.LastActivity = time.Now()
			return cart
		}
	}
	return nil
}

func (store *Store) DeleteCartItem(userID int, itemID int) {
	cart := store.Carts[userID]

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			cart.LastActivity = time.Now()
			break
		}
	}
	if len(cart.Items) == 0 {
		delete(store.Carts, userID)
	}
}

func (store *Store) CreateOrderFromCart(cart *models.Cart, total int) *models.Order {
	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     cart.UserID,
		Items:      cart.Items,
		TotalPrice: total,
		Status:     "paid",
	}
	store.Orders[order.ID] = order
	store.NextOrderId += 1
	delete(store.Carts, cart.UserID)

	return order
}

func (store *Store) GetOrderByIdempotencyKey(key string) *models.IdempotencyRecord {
	order := store.IdempotencyKey[key]
	return order
}

func (store *Store) SaveIdempotencyKey(key string, request models.CreateOrderFromCartRequest, order *models.Order) {
	store.IdempotencyKey[key] = &models.IdempotencyRecord{
		IdempotencyKey: key,
		Request:        request,
		Order:          order,
	}
}
