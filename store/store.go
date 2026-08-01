package store

import (
	"checkout-api/models"
	"sync"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	mu          sync.Mutex
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Carts       map[int]*models.Cart
	Idempotency map[string]models.IdempotencyRecord
	NextOrderId int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Carts:       make(map[int]*models.Cart),
		Idempotency: make(map[string]models.IdempotencyRecord),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Category:    "electronics",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "electronics",
		Price:       8000,
		StockSize:   100,
	}

	return store
}

func (store *Store) GetItems() []*models.Item {
	store.mu.Lock()
	defer store.mu.Unlock()
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
	//this functions returns all items 
}

func (store *Store) GetItem(id int) *models.Item {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.Items[id]
	// but this function returns only one item and finds them by id
}

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status string) *models.Order {
	store.mu.Lock()
	defer store.mu.Unlock()
	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}
	store.Orders[store.NextOrderId] = order
	store.NextOrderId++ // It's increasing by 1, so next order will have unused ID
	return order        //  but NextOrderId is not returned here, it is stored
}

func (store *Store) GetUserOrders(id int) []*models.Order { // So now we can see all orders done by spesific user
	store.mu.Lock()
	defer store.mu.Unlock()
	userOrders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == id {
			userOrders = append(userOrders, order)
		}
	}
	return userOrders
}

//Cart and Idempotency methods 

func (store *Store) GetCart(userID int) *models.Cart {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, exists := store.Carts[userID]
	if !exists {
		return nil
	}

	// 30 minutes  reset
	if time.Since(cart.UpdatedAt) > 30*time.Minute {
		delete(store.Carts, userID)
		return nil
	}

	return cart
}

func (store *Store) UpdateCartItem(userID, itemID, quantity int) *models.Cart {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, exists := store.Carts[userID]
	if !exists {
		cart = &models.Cart{
			UserID: userID,
			Items:  []models.CartItem{},
		}
		store.Carts[userID] = cart
	}

	found := false
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items[i].Quantity = quantity
			found = true
			break
		}
	}

	if !found {
		cart.Items = append(cart.Items, models.CartItem{ItemID: itemID, Quantity: quantity})
	}

	cart.UpdatedAt = time.Now()
	return cart
}

func (store *Store) RemoveCartItem(userID, itemID int) (bool, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, exists := store.Carts[userID]
	if !exists {
		return false, false
	}

	newItems := []models.CartItem{}
	for _, item := range cart.Items {
		if item.ItemID != itemID {
			newItems = append(newItems, item)
		}
	}

	if len(newItems) == 0 {
		delete(store.Carts, userID)
		return true, true // cart deleted
	}

	cart.Items = newItems
	cart.UpdatedAt = time.Now()
	return true, false
}

func (store *Store) ClearCart(userID int) {
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.Carts, userID)
}

func (store *Store) GetIdempotencyRecord(key string) (models.IdempotencyRecord, bool) {
	store.mu.Lock()
	defer store.mu.Unlock()

	rec, exists := store.Idempotency[key]
	if !exists {
		return models.IdempotencyRecord{}, false
	}

	// Idempotency TTL: 24h
	if time.Since(rec.CreatedAt) > 24*time.Hour {
		delete(store.Idempotency, key)
		return models.IdempotencyRecord{}, false
	}

	return rec, true
}

func (store *Store) SaveIdempotencyRecord(key string, reqBody string, statusCode int, response []byte) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.Idempotency[key] = models.IdempotencyRecord{
		RequestBody: reqBody,
		StatusCode:  statusCode,
		Response:    response,
		CreatedAt:   time.Now(),
	}
}