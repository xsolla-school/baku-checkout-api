package store

import (
	"checkout-api/models"
	"errors"
	"time"
)

// Store is an in-memory store for items and orders.
type Store struct {
	items              map[int]*models.Item
	orders             map[int]*models.Order
	nextOrderID        int
	carts              map[int]*models.Cart
	idempotencyResults map[string]models.IdempotencyResult
}

// NewStore creates a Store pre-loaded with seed data.
func NewStore() *Store {
	store := &Store{
		items:              make(map[int]*models.Item),
		orders:             make(map[int]*models.Order),
		nextOrderID:        1,
		carts:              make(map[int]*models.Cart),
		idempotencyResults: make(map[string]models.IdempotencyResult),
	}

	store.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	store.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	store.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return store
}

// GetItems returns all available items.
func (store *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(store.items))
	for _, item := range store.items {
		items = append(items, item)
	}
	return items
}

// GetItem returns a single item by ID, or nil if not found.
func (store *Store) GetItem(id int) *models.Item {
	return store.items[id]
}

// CreateOrder creates a new order and returns it.
func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	order := &models.Order{
		ID:     store.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	store.orders[order.ID] = order
	store.nextOrderID++
	return order
}

func (store *Store) GetOrdersByUserID(userID int) []*models.Order {
	orders := make([]*models.Order, 0, len(store.orders))

	for _, order := range store.orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) CreateUserCart(cart *models.Cart) {
	store.carts[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) (*models.Cart, error) {
	if c, ok := store.carts[userID]; ok {
		return c, nil
	}
	return nil, errors.New("user not found")
}

func (store *Store) UpdateUserCartItemQuantity(userID int, itemID int, quantity int) *models.Cart {
	cart, _ := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			return cart
		}
	}
	return nil
}

func (store *Store) DeleteUserCartItem(userID int, itemID int) *models.Cart {
	cart, _ := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}
	found := false
	newCart := make([]models.LineItem, 0, len(cart.Items))
	for _, item := range cart.Items {
		if item.ItemID == itemID {
			found = true
			continue
		}
		newCart = append(newCart, item)
	}
	if found == false {
		return nil
	}
	cart.Items = newCart

	if len(cart.Items) == 0 {
		delete(store.carts, cart.UserID)
		return &models.Cart{
			ID:     cart.ID,
			UserID: cart.UserID,
			Items:  []models.LineItem{},
		}

	}
	return cart

}
func (store *Store) GetIdempotencyResult(key string) *models.IdempotencyResult {
	result, ok := store.idempotencyResults[key]
	if !ok {
		return nil
	}
	if time.Since(result.CreatedAt) > 24*time.Hour {
		delete(store.idempotencyResults, key)
		return nil
	}
	return &result
}

func (store *Store) SaveIdempotencyResult(key string, result models.IdempotencyResult) {
	store.idempotencyResults[key] = result
}

func (store *Store) DeleteCart(userID int) {
	delete(store.carts, userID)
}
