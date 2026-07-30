package store

import (
	"checkout-api/models"
	"fmt"
	"sync"
)

type Store struct {
	mu          sync.RWMutex
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Carts       map[int]*models.Cart // Key: UserID
	NextOrderId int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Carts:       make(map[int]*models.Cart),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{ID: 1, Name: "Laptop", Category: "electronics", Description: "Laptop", Price: 120000, StockSize: 100}
	store.Items[2] = &models.Item{ID: 2, Name: "Mouse", Category: "accessories", Description: "Mouse", Price: 2500, StockSize: 100}
	store.Items[3] = &models.Item{ID: 3, Name: "Keyboard", Category: "accessories", Description: "Keyboard", Price: 8000, StockSize: 100}

	return store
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
	if !exists {
		cart = &models.Cart{
			UserID: userID,
			Items:  make([]models.LineItem, 0),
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

	// Remove item from slice
	cart.Items = append(cart.Items[:itemIndex], cart.Items[itemIndex+1:]...)

	// Rule: If last item removed → delete the entire cart
	if len(cart.Items) == 0 {
		delete(store.Carts, userID)
	}

	return 204, nil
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
