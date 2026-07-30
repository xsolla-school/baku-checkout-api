package store

import (
	"checkout-api/models"
	"fmt"
)

// Store is an in-memory store for items and orders.
type Store struct {
	items           map[int]*models.Item
	orders          map[int]*models.Order
	nextOrderID     int
	carts           map[int]*models.Cart
	IdempotencyKeys map[string]*models.Order
}

// NewStore creates a Store pre-loaded with seed data.
func NewStore() *Store {
	s := &Store{
		items:           make(map[int]*models.Item),
		orders:          make(map[int]*models.Order),
		nextOrderID:     1,
		carts:           make(map[int]*models.Cart),
		IdempotencyKeys: make(map[string]*models.Order),
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return s
}

// GetItems returns all available items.
func (s *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items
}

// GetItem returns a single item by ID, or nil if not found.
func (s *Store) GetItem(id int) *models.Item {
	return s.items[id]
}

// CreateOrder creates a new order and returns it.
func (s *Store) CreateOrder(idempotencyKey string, userID int, items []models.LineItem, total int, status string) *models.Order {

	if exist, ok := s.IdempotencyKeys[idempotencyKey]; ok {
		fmt.Println(*exist)
		return exist
	}

	orderResponse := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	s.orders[orderResponse.ID] = orderResponse
	s.nextOrderID++

	s.IdempotencyKeys[idempotencyKey] = orderResponse
	return orderResponse
}

func (s *Store) CreateUserCart(cart *models.Cart) {
	s.carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := s.carts[userID]; ok {
		return c
	}
	return nil
}
func (s *Store) UpdateCartQuantity(userCart *models.Cart, itemID, quantity int) *models.Cart {

	for index := range userCart.Items {
		if userCart.Items[index].ItemID == itemID {
			userCart.Items[index].Quantity = quantity
		}
	}

	return userCart
}

func (s *Store) DeleteItem(itemID int, userCart *models.Cart, userID int) string {
	afterDeleteList := make([]models.LineItem, 0, len(userCart.Items))
	for _, lineItem := range userCart.Items {
		if lineItem.ItemID != itemID {
			afterDeleteList = append(afterDeleteList, lineItem)
		}
	}
	if len(afterDeleteList) == 0 {
		delete(s.carts, userID)
	}
	userCart.Items = afterDeleteList
	return "Item deleted"
}
