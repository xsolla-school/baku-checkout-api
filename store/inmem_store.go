package store

import (
	"context"
	"errors"
	"time"

	"checkout-api/models"
)

// InMemStore is an in-memory store for items and orders.
type InMemStore struct {
	items              map[int]*models.Item
	orders             map[int]*models.Order
	carts              map[int]*models.Cart
	users              map[string]*models.User
	idempotencyRecords map[string]*models.IdempotencyRecord
	nextOrderID        int
	nextUserID         int
}

// NewInMemStore creates a Store pre-loaded with seed data.
func NewInMemStore() *InMemStore {
	s := &InMemStore{
		items:              make(map[int]*models.Item),
		orders:             make(map[int]*models.Order),
		carts:              make(map[int]*models.Cart),
		users:              make(map[string]*models.User),
		idempotencyRecords: make(map[string]*models.IdempotencyRecord),
		nextOrderID:        1,
		nextUserID:         1,
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return s
}

func (s *InMemStore) GetItems(_ context.Context) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items, nil
}

func (s *InMemStore) GetItem(_ context.Context, id int) (*models.Item, error) {
	return s.items[id], nil
}

func (s *InMemStore) ItemInStock(_ context.Context, itemID, needed int) (bool, error) {
	item, ok := s.items[itemID]
	if !ok {
		return false, nil
	}
	return item.Stock >= needed, nil
}

func (s *InMemStore) IncreaseStock(_ context.Context, itemID, amount int) error {
	item, ok := s.items[itemID]
	if !ok {
		return nil
	}
	item.Stock += amount
	return nil
}

func (s *InMemStore) CreateOrder(_ context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	order := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	s.orders[order.ID] = order
	s.nextOrderID++
	return order, nil
}

func (s *InMemStore) CreateUserCart(_ context.Context, cart *models.Cart) error {
	s.carts[cart.UserID] = cart
	return nil
}

func (s *InMemStore) GetUserCart(_ context.Context, userID int) (*models.Cart, error) {
	if c, ok := s.carts[userID]; ok {
		return c, nil
	}
	return nil, nil
}

func (s *InMemStore) DeleteUserCart(_ context.Context, userID int) error {
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) UpdateCartItem(_ context.Context, userID int, itemID int, quantity int) (bool, error) {
	cart := s.carts[userID]
	if cart == nil {
		return false, nil
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			return true, nil
		}
	}
	return false, nil
}

func (s *InMemStore) RemoveCartItem(_ context.Context, userID int, itemID int) (bool, error) {
	cart := s.carts[userID]
	if cart == nil {
		return false, nil
	}

	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			return true, nil
		}
	}
	return false, nil
}

func (s *InMemStore) CreateIdempotencyRecord(_ context.Context, key string, record *models.IdempotencyRecord) error {
	s.idempotencyRecords[key] = record
	return nil
}

func (s *InMemStore) GetIdempotencyRecord(_ context.Context, key string) (*models.IdempotencyRecord, error) {
	if r, ok := s.idempotencyRecords[key]; ok {
		return r, nil
	}
	return nil, nil
}

func (s *InMemStore) DeleteIdempotencyRecord(_ context.Context, key string) error {
	delete(s.idempotencyRecords, key)
	return nil
}

func (s *InMemStore) CreateUser(_ context.Context, username, passwordHash string) (*models.User, error) {
	if _, ok := s.users[username]; ok {
		return nil, ErrUserExists
	}

	user := &models.User{
		ID:        s.nextUserID,
		Username:  username,
		Password:  passwordHash,
		CreatedAt: time.Now(),
	}
	s.users[username] = user
	s.nextUserID++
	return user, nil
}

func (s *InMemStore) GetUserByUsername(_ context.Context, username string) (*models.User, error) {
	if user, ok := s.users[username]; ok {
		return user, nil
	}
	return nil, errors.New("user not found")
}
