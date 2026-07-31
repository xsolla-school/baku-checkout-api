package store

import (
	"checkout-api/models"
	"fmt"
	"sync"
	"time"
)

type Store struct {
	mu             sync.RWMutex
	Items          map[int]*models.Item
	Orders         map[int]*models.Order
	Carts          map[int]*models.Cart
	IdempotencyMap map[string]*models.IdempotencyRecord
	NextOrderId    int
}

func NewStore() *Store {
	store := &Store{
		Items:          make(map[int]*models.Item),
		Orders:         make(map[int]*models.Order),
		Carts:          make(map[int]*models.Cart),
		IdempotencyMap: make(map[string]*models.IdempotencyRecord),
		NextOrderId:    1,
	}

	store.Items[1] = &models.Item{ID: 1, Name: "Laptop", Category: "electronics", Description: "Laptop", Price: 120000, StockSize: 100}
	store.Items[2] = &models.Item{ID: 2, Name: "Mouse", Category: "accessories", Description: "Mouse", Price: 2500, StockSize: 100}
	store.Items[3] = &models.Item{ID: 3, Name: "Keyboard", Category: "accessories", Description: "Keyboard", Price: 8000, StockSize: 100}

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
	store.mu.RLock()
	defer store.mu.RUnlock()

	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		itemCopy := *item
		items = append(items, &itemCopy)
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	store.mu.RLock()
	defer store.mu.RUnlock()

	item, exists := store.Items[id]
	if !exists {
		return nil
	}
	itemCopy := *item
	return &itemCopy
}
func (store *Store) UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if store.Carts == nil {
		store.Carts = make(map[int]*models.Cart)
	}

	item, exists := store.Items[itemID]
	if !exists {
		return nil, 404, fmt.Errorf("item not found")
	}
	if item.StockSize < quantity {
		return nil, 400, fmt.Errorf("insufficient stock")
	}

	cart, exists := store.Carts[userID]

	if exists && time.Since(cart.UpdatedAt) > 30*time.Minute {
		cart = nil
		delete(store.Carts, userID)
	}

	if cart == nil {
		cart = &models.Cart{
			UserID:    userID,
			Items:     make([]models.LineItem, 0),
			UpdatedAt: time.Now(),
		}
		store.Carts[userID] = cart
	}

	itemUpdated := false
	for i, line := range cart.Items {
		if line.ItemID == itemID {
			cart.Items[i].Quantity = quantity
			cart.Items[i].Price = item.Price
			itemUpdated = true
			break
		}
	}

	if !itemUpdated {
		cart.Items = append(cart.Items, models.LineItem{
			ItemID:   itemID,
			Quantity: quantity,
			Price:    item.Price,
		})
	}

	cart.UpdatedAt = time.Now()

	cartCopy := *cart
	cartCopy.Items = append([]models.LineItem(nil), cart.Items...)
	return &cartCopy, 200, nil
}

func (store *Store) RemoveCartItem(userID int, itemID int) (int, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	cart, exists := store.Carts[userID]
	if !exists {
		return 404, fmt.Errorf("cart not found")
	}

	// Reset state and reject if inactive for more than 30 minutes
	if time.Since(cart.UpdatedAt) > 30*time.Minute {
		delete(store.Carts, userID)
		return 404, fmt.Errorf("cart expired due to inactivity")
	}

	itemIndex := -1
	for i, line := range cart.Items {
		if line.ItemID == itemID {
			itemIndex = i
			break
		}
	}

	if itemIndex == -1 {
		return 404, fmt.Errorf("item not found in cart")
	}

	cart.Items = append(cart.Items[:itemIndex], cart.Items[itemIndex+1:]...)

	if len(cart.Items) == 0 {
		delete(store.Carts, userID)
	} else {
		cart.UpdatedAt = time.Now()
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
