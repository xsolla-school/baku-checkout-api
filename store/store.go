package store

import (
	"checkout-api/models"
	"time"
)

// Store is an in-memory store for items and orders.

type cartEntry struct {
	cart       *models.Cart
	lastAccess time.Time
}

type Store struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	nextOrderID int
	carts       map[int]*cartEntry
	cartTTL     time.Duration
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
		carts:       make(map[int]*cartEntry),
		cartTTL:     30 * time.Minute,
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	go s.deleteExpiredCarts()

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
	s.carts[cart.UserID] = &cartEntry{cart: cart, lastAccess: time.Now()}
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := s.carts[userID]; ok {
		c.lastAccess = time.Now()
		return c.cart
	}
	return nil
}

func (s *Store) deleteExpiredCarts() {
	ticker := time.NewTicker(time.Minute)
	for range ticker.C {
		now := time.Now()
		for userID, entry := range s.carts {
			if now.Sub(entry.lastAccess) > s.cartTTL {
				delete(s.carts, userID)
			}
		}
	}
}
