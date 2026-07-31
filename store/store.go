package store

import (
	"checkout-api/models"
	"fmt"
	"sync"
	"time"
)

// Store is an in-memory store for items and orders.
type Store struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	nextOrderID int
	carts       map[int]*models.Cart
	mu          sync.Mutex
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

	s.carts[1] = &models.Cart{
		ID:     "1",
		UserID: 1,
		Items: []*models.LineItem{
			{ItemID: 1,
				Quantity: 2,
				Price:    1500},
			{ItemID: 3, Quantity: 1, Price: 3200},
		},
		UpdatedAt: time.Now().Add(10 * time.Minute),
	}

	s.carts[2] = &models.Cart{
		ID:     "2",
		UserID: 2,
		Items: []*models.LineItem{
			{ItemID: 2, Quantity: 5, Price: 800},
		},
		UpdatedAt: time.Now().Add(1 * time.Minute),
	}

	s.carts[3] = &models.Cart{
		ID:     "3",
		UserID: 3,
		Items: []*models.LineItem{
			{ItemID: 4, Quantity: 1, Price: 12500},
			{ItemID: 5, Quantity: 3, Price: 450},
			{ItemID: 6, Quantity: 2, Price: 2100},
		},
		UpdatedAt: time.Now().Add(15 * time.Minute),
	}

	s.carts[4] = &models.Cart{
		ID:     "4",
		UserID: 4,
		Items: []*models.LineItem{
			{ItemID: 7, Quantity: 4, Price: 670},
			{ItemID: 8, Quantity: 1, Price: 9900},
		},
		UpdatedAt: time.Now().Add(-29 * time.Minute).Add(-50 * time.Second),
	}

	s.carts[5] = &models.Cart{
		ID:     "5",
		UserID: 5,
		Items: []*models.LineItem{
			{ItemID: 9, Quantity: 2, Price: 5400},
		},
		UpdatedAt: time.Now().Add(2 * time.Minute),
	}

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
func (s *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	order := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	s.orders[order.ID] = order
	s.nextOrderID++
	return order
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

func (s *Store) DeleteCart(userId int) {
	delete(s.carts, userId)
}

func (s *Store) StartCleanupCart(interval, ttl time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			s.cleanupCart(ttl)
		}
	}()
}

func (s *Store) cleanupCart(ttl time.Duration) {
	fmt.Println("checking cart to cleanup")
	s.mu.Lock()
	defer s.mu.Unlock()

	for key, cart := range s.carts {
		if time.Since(cart.UpdatedAt) > ttl {
			fmt.Println("deleting cart from db", cart)
			delete(s.carts, key)
		}
	}
}
