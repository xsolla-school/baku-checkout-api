package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"sync"
	"time"
)

// Store is an in-memory store for items, orders, carts, and idempotency keys.
type Store struct {
	mu          sync.Mutex // Mutex Lock
	items       map[int]*models.Item
	orders      map[int]*models.Order
	nextOrderID int
	carts       map[int]*models.Cart
	idempotency map[string]*models.IdempotencyRecord
}

// NewStore creates a Store pre-loaded with seed data.
func NewStore() *Store {
	s := &Store{
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		nextOrderID: 1,
		carts:       make(map[int]*models.Cart),
		idempotency: make(map[string]*models.IdempotencyRecord),
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	go s.startGarbageCollector() // Start the garbage collector in the background

	return s
}

const (
	CartTTL        = 30 * time.Minute
	IdempotencyTTL = 24 * time.Hour
)

// GetItems returns all available items.
func (s *Store) GetItems(ctx context.Context) []*models.Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items
}

// GetItem returns a single item by ID, or nil if not found.
func (s *Store) GetItem(ctx context.Context, id int) *models.Item {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.items[id]
}

// CreateOrder creates a new order and returns it.
func (s *Store) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order {
	s.mu.Lock()
	defer s.mu.Unlock()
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

func (s *Store) GetOrdersByUserID(ctx context.Context, userID int) []*models.Order {
	s.mu.Lock()
	defer s.mu.Unlock()
	userOrders := make([]*models.Order, 0)
	for _, order := range s.orders {
		if order.UserID == userID {
			userOrders = append(userOrders, order)
		}
	}
	return userOrders
}

func (s *Store) CreateUserCart(ctx context.Context, cart *models.Cart) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart.UpdatedAt = time.Now() // time
	s.carts[cart.UserID] = cart
}

// Private helper to prevent deadlocks when other locked methods need the cart
func (s *Store) getUserCartLocked(ctx context.Context, userID int) *models.Cart {
	if c, ok := s.carts[userID]; ok {
		// enforce TTL expiration
		if time.Since(c.UpdatedAt) > CartTTL {
			delete(s.carts, userID)
			return nil
		}
		c.UpdatedAt = time.Now() // refresh TTL on access
		return c
	}
	return nil
}

func (s *Store) GetUserCart(ctx context.Context, userID int) *models.Cart {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.getUserCartLocked(ctx, userID)
}

func (s *Store) UpdateCartItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart := s.getUserCartLocked(ctx, userID)
	if cart == nil {
		return nil, fmt.Errorf("cart not found")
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
		return nil, fmt.Errorf("item not found in cart")
	}

	cart.UpdatedAt = time.Now()
	return cart, nil
}

func (s *Store) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart := s.getUserCartLocked(ctx, userID)

	if cart == nil {
		return false, fmt.Errorf("cart not found")
	}

	itemIdx := -1

	for i, item := range cart.Items {
		if item.ItemID == itemID {
			itemIdx = i
			break
		}
	}

	if itemIdx == -1 {
		return false, fmt.Errorf("item not found in cart")
	}

	cart.Items = append(cart.Items[:itemIdx], cart.Items[itemIdx+1:]...)

	if len(cart.Items) == 0 {
		delete(s.carts, userID)
		return true, nil // Returns true if the cart was completely deleted
	}

	cart.UpdatedAt = time.Now()
	return false, nil
}

func (s *Store) DeleteCart(ctx context.Context, userID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.carts, userID)
}

func (s *Store) ReserveIdempotencyKey(ctx context.Context, key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record, ok := s.idempotency[key]; ok {
		if time.Since(record.CreatedAt) <= IdempotencyTTL {
			return false // Key is already taken
		}
	}

	// Reserve it immediately as "pending"
	s.idempotency[key] = &models.IdempotencyRecord{
		CreatedAt: time.Now(),
	}
	return true
}

func (s *Store) GetIdempotencyRecord(ctx context.Context, key string) *models.IdempotencyRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	if record, ok := s.idempotency[key]; ok {
		if time.Since(record.CreatedAt) <= IdempotencyTTL {
			return record
		}
		delete(s.idempotency, key) // Cleanup expired
	}
	return nil
}

func (s *Store) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.idempotency[key] = record // Overwrites the pending reservation with real data
}

// startGarbageCollector runs continuously in the background, cleaning up expired data.
func (s *Store) startGarbageCollector() {
	ticker := time.NewTicker(5 * time.Minute)

	defer ticker.Stop() // to stop ticker

	for range ticker.C { // listen to the ticker channel
		s.mu.Lock() // Lock the store so we don't crash while deleting

		for userID, cart := range s.carts {
			if time.Since(cart.UpdatedAt) > CartTTL {
				delete(s.carts, userID)
			}
		}

		for key, record := range s.idempotency {
			if time.Since(record.CreatedAt) > IdempotencyTTL {
				delete(s.idempotency, key)
			}
		}

		s.mu.Unlock() // Unlock immediately so HTTP requests can continue
	}
}

// CreateUser is a mock implementation to satisfy the ItemStore interface
func (s *Store) CreateUser(ctx context.Context, username, password string) error {
	// We are fully on Postgres now, so this just satisfies the Go compiler
	return nil
}

func (s *Store) FindUserByUsername(ctx context.Context, username string) (*models.User, error) {
	return nil, fmt.Errorf("not implemented in memory store")
}

func (s *Store) SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error {
	return nil
}

func (s *Store) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	return nil, fmt.Errorf("not implemented in memory store")
}

func (s *Store) RevokeRefreshToken(ctx context.Context, token string) error {
	return nil
}
