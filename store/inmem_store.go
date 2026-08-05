package store

import (
	"checkout-api/models"
	"context"
)

// InMemStore is an in-memory store for items and orders.
type InMemStore struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	carts       map[int]*models.Cart
	users       map[string]*models.User
	nextOrderID int
	nextUserID  int
}

// NewInMemStore creates a Store pre-loaded with seed data.
func NewInMemStore() *InMemStore {
	s := &InMemStore{
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		carts:       make(map[int]*models.Cart),
		users:       make(map[string]*models.User),
		nextOrderID: 1,
		nextUserID:  1,
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return s
}

// GetItems returns all available items.
func (s *InMemStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *InMemStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	return s.items[id], nil
}

// CreateOrder creates a new order and returns it.
func (s *InMemStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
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

func (s *InMemStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	if _, ok := s.carts[cart.UserID]; ok {
		return ErrCartExists
	}
	s.carts[cart.UserID] = cart
	return nil
}

func (s *InMemStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	var cart *models.Cart
	if c, ok := s.carts[userID]; ok {
		cart = c
		return cart, nil
	}
	return cart, nil
}

func (s *InMemStore) DeleteUserCart(ctx context.Context, userID int) error {
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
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

func (s *InMemStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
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

func (s *InMemStore) CreateUser(ctx context.Context, username string, password string) (*models.User, error) {
	if s.users[username] != nil {
		return nil, ErrUsernameTaken
	}
	user := &models.User{
		ID:       s.nextUserID,
		Username: username,
		Password: password,
	}
	s.users[username] = user
	s.nextUserID++
	return user, nil
}

func (s *InMemStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	return s.users[username], nil
}
