package store

import (
	"checkout-api/models"
)

// Store is an in-memory store for items and orders.
type Store struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	nextOrderID int
	carts       map[int]*models.Cart
}

func (s *Store) DeleteUserCart(userID int) {
	if _, ok := s.carts[userID]; ok {
		delete(s.carts, userID)
	}
}

// NewStore creates a Store pre-loaded with seed data.
func NewStore() *Store {
	s := &Store{
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		nextOrderID: 1,
		carts:       make(map[int]*models.Cart),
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
func (s *Store) CreateOrder(userID int) *models.Order {
	cart := s.GetUserCart(userID)
	var total int
	for _, item := range cart.Items {
		total += item.Price * item.Quantity
	}
	order := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Cart:   cart,
		Total:  total,
		Status: models.PaymentStatusPending,
	}
	s.orders[order.ID] = order
	s.nextOrderID++
	return order
}

func (s *Store) GetOrder(id int) *models.Order {
	return s.orders[id]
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
