package store

import (
	"context"
	"fmt"
	"time"

	"checkout-api/internal/models"
)

type InMemStore struct {
	items              map[int]*models.Item
	orders             map[int]*models.Order
	carts              map[int]*models.Cart
	usersByEmail       map[string]*models.User
	idempotencyRecords map[string]*models.IdempotencyRecord
	refreshTokens      map[string]*models.RefreshToken
	nextOrderID        int
	nextUserID         int
}

func NewInMemStore() *InMemStore {
	now := time.Now()

	return &InMemStore{
		items: map[int]*models.Item{
			1: {ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10, CreatedAt: now},
			2: {ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50, CreatedAt: now},
			3: {ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30, CreatedAt: now},
		},
		orders:             make(map[int]*models.Order),
		carts:              make(map[int]*models.Cart),
		usersByEmail:       make(map[string]*models.User),
		idempotencyRecords: make(map[string]*models.IdempotencyRecord),
		refreshTokens:      make(map[string]*models.RefreshToken),
		nextOrderID:        1,
		nextUserID:         1,
	}
}

func (s *InMemStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		itemCopy := *item
		items = append(items, &itemCopy)
	}

	return items, nil
}

func (s *InMemStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	item, ok := s.items[id]
	if !ok {
		return nil, ErrItemNotFound
	}

	itemCopy := *item
	return &itemCopy, nil
}

func (s *InMemStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	if status == "paid" {
		for _, item := range items {
			storeItem, ok := s.items[item.ItemID]
			if !ok {
				return nil, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
			}
			if storeItem.Stock < item.Quantity {
				return nil, fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID)
			}
		}
	}

	order := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  append([]models.LineItem(nil), items...),
		Total:  total,
		Status: status,
	}
	s.orders[order.ID] = order
	s.nextOrderID++

	if status == "paid" {
		for _, item := range items {
			s.items[item.ItemID].Stock -= item.Quantity
		}
	}

	return order, nil
}

func (s *InMemStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	cartCopy := &models.Cart{
		ID:     cart.ID,
		UserID: cart.UserID,
		Items:  append([]models.LineItem(nil), cart.Items...),
	}
	s.carts[cart.UserID] = cartCopy

	return nil
}

func (s *InMemStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	cart, ok := s.carts[userID]
	if !ok {
		return nil, ErrCartNotFound
	}

	cartCopy := &models.Cart{
		ID:     cart.ID,
		UserID: cart.UserID,
		Items:  append([]models.LineItem(nil), cart.Items...),
	}

	return cartCopy, nil
}

func (s *InMemStore) DeleteUserCart(ctx context.Context, userID int) error {
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	cart, ok := s.carts[userID]
	if !ok {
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

func (s *InMemStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	cart, ok := s.carts[userID]
	if !ok {
		return false, ErrCartNotFound
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			return true, nil
		}
	}

	return false, ErrCartItemNotFound
}

func (s *InMemStore) GetUserByEmail(ctx context.Context, email string) (*models.User, error) {
	user, ok := s.usersByEmail[email]
	if !ok {
		return nil, ErrUserNotFound
	}

	userCopy := *user
	return &userCopy, nil
}

func (s *InMemStore) CreateUser(ctx context.Context, email string, password string) (*models.User, error) {
	user := &models.User{
		ID:        s.nextUserID,
		Email:     email,
		Password:  password,
		CreatedAt: time.Now(),
	}
	s.usersByEmail[email] = user
	s.nextUserID++

	userCopy := *user
	return &userCopy, nil
}

func (s *InMemStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	record, ok := s.idempotencyRecords[key]
	if !ok {
		return nil, nil
	}

	recordCopy := *record
	recordCopy.Response = append([]byte(nil), record.Response...)
	return &recordCopy, nil
}

func (s *InMemStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	s.idempotencyRecords[key] = &models.IdempotencyRecord{
		Response:   append([]byte(nil), record.Response...),
		StatusCode: record.StatusCode,
		Expiry:     record.Expiry,
	}

	return nil
}

func (s *InMemStore) SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error {
	tokenCopy := *token
	s.refreshTokens[token.Token] = &tokenCopy

	return nil
}

func (s *InMemStore) GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error) {
	refreshToken, ok := s.refreshTokens[token]
	if !ok {
		return nil, nil
	}

	tokenCopy := *refreshToken
	return &tokenCopy, nil
}

func (s *InMemStore) DeactivateRefreshToken(ctx context.Context, token string) error {
	refreshToken, ok := s.refreshTokens[token]
	if !ok {
		return nil
	}

	refreshToken.IsActive = false
	return nil
}
