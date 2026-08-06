package store

import (
	"context"

	"checkout-api/internal/models"
)

// InMemStore is an in-memory store for items and orders.
type InMemStore struct {
	items              map[int]*models.Item
	orders             map[int]*models.Order
	carts              map[int]*models.Cart
	users              map[string]*models.User
	idempotencyRecords map[string]*models.IdempotencyRecord
	refreshTokens      map[string]*models.RefreshToken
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
		refreshTokens:      make(map[string]*models.RefreshToken),
		nextOrderID:        1,
		nextUserID:         1,
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return s
}

// GetItems returns all available items.
func (s *InMemStore) GetItems(_ context.Context) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *InMemStore) GetItem(_ context.Context, id int) (*models.Item, error) {
	item := s.items[id]
	if item == nil {
		return nil, ErrItemNotFound
	}
	return item, nil
}

// CreateOrder creates a new order and returns it.
func (s *InMemStore) CreateOrder(_ context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	if status == "paid" {
		for _, item := range items {
			storeItem := s.items[item.ItemID]
			if storeItem != nil {
				storeItem.Stock -= item.Quantity
			}
		}
	}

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
	cart, ok := s.carts[userID]
	if !ok {
		return nil, ErrCartNotFound
	}
	return cart, nil

}

func (s *InMemStore) DeleteUserCart(_ context.Context, userID int) error {
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) UpdateCartItem(_ context.Context, userID int, itemID int, quantity int) (bool, error) {
	cart := s.carts[userID]
	if cart == nil {
		return false, ErrCartNotFound
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			return true, nil
		}
	}

	return false, ErrCartItemNotFound
}
func (s *InMemStore) RemoveCartItem(_ context.Context, userID int, itemID int) (bool, error) {
	cart := s.carts[userID]
	if cart == nil {
		return false, ErrCartNotFound
	}

	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			return true, nil
		}
	}

	return false, ErrCartItemNotFound
}

func (s *InMemStore) GetUserByEmail(_ context.Context, email string) (*models.User, error) {
	user := s.users[email]
	if user == nil {
		return nil, ErrUserNotFound
	}

	return user, nil
}

func (s *InMemStore) CreateUser(_ context.Context, email string, password string) (*models.User, error) {
	user := &models.User{
		ID:       s.nextUserID,
		Email:    email,
		Password: password,
	}
	s.users[email] = user
	s.nextUserID++

	return user, nil
}

func (s *InMemStore) GetIdempotencyRecord(_ context.Context, key string) (*models.IdempotencyRecord, error) {
	record := s.idempotencyRecords[key]
	if record == nil {
		return nil, nil
	}

	return record, nil
}

func (s *InMemStore) SaveIdempotencyRecord(_ context.Context, key string, record *models.IdempotencyRecord) error {
	s.idempotencyRecords[key] = record
	return nil
}

func (s *InMemStore) SaveRefreshToken(_ context.Context, token *models.RefreshToken) error {
	s.refreshTokens[token.Token] = token
	return nil
}

func (s *InMemStore) GetRefreshToken(_ context.Context, token string) (*models.RefreshToken, error) {
	refreshToken := s.refreshTokens[token]
	if refreshToken == nil {
		return nil, nil
	}

	return refreshToken, nil
}

func (s *InMemStore) DeactivateRefreshToken(_ context.Context, token string) error {
	refreshToken := s.refreshTokens[token]
	if refreshToken == nil {
		return nil
	}

	refreshToken.IsActive = false
	return nil
}
