package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Store interface {
	// Items
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateItem(ctx context.Context, item *models.Item) error
	UpdateItem(ctx context.Context, item *models.Item) error
	DeleteItem(ctx context.Context, id int) error

	// Users
	CreateUser(ctx context.Context, user *models.User) error
	GetUser(ctx context.Context, id int) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	UpdateUser(ctx context.Context, user *models.User) error
	DeleteUser(ctx context.Context, id int) error
	ListUsers(ctx context.Context) ([]*models.User, error)

	// Sessions
	CreateSession(ctx context.Context, session *models.Session) error
	GetSession(ctx context.Context, id string) (*models.Session, error)
	DeleteSession(ctx context.Context, id string) error

	// Carts
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	AddToCart(ctx context.Context, userID int, item models.LineItem) error
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	DeleteUserCart(ctx context.Context, userID int) error

	// Orders
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]*models.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status string) error
	DecrementStock(ctx context.Context, itemID int, quantity int) error
}

type PostgresStore struct {
	conn *pgxpool.Pool
}

func NewPostgresStore(conn *pgxpool.Pool) *PostgresStore {
	return &PostgresStore{conn: conn}
}

type InMemStore struct {
	mu       sync.RWMutex
	items    map[int]*models.Item
	users    map[int]*models.User
	sessions map[string]*models.Session
	carts    map[int]*models.Cart
	orders   map[int]*models.Order
}

var (
	inMemStoreInstance *InMemStore
	once               sync.Once
)

func NewInMemStore() *InMemStore {
	once.Do(func() {
		inMemStoreInstance = &InMemStore{
			items:    make(map[int]*models.Item),
			users:    make(map[int]*models.User),
			sessions: make(map[string]*models.Session),
			carts:    make(map[int]*models.Cart),
			orders:   make(map[int]*models.Order),
		}
		// Seed default data for tests
		inMemStoreInstance.items[1] = &models.Item{ID: 1, Name: "Laptop", Price: 1000, Stock: 10}
		inMemStoreInstance.items[2] = &models.Item{ID: 2, Name: "Mouse", Price: 50, Stock: 100}
	})
	return inMemStoreInstance
}

func ClearInMemStore() {
	inMemStoreInstance = &InMemStore{
		items:    make(map[int]*models.Item),
		users:    make(map[int]*models.User),
		sessions: make(map[string]*models.Session),
		carts:    make(map[int]*models.Cart),
		orders:   make(map[int]*models.Order),
	}
	// Seed default data for tests
	inMemStoreInstance.items[1] = &models.Item{ID: 1, Name: "Laptop", Price: 1000, Stock: 10}
	inMemStoreInstance.items[2] = &models.Item{ID: 2, Name: "Mouse", Price: 50, Stock: 100}
}

// InMemStore implementation placeholder - I need to implement these to satisfy the interface if they were in common.go
// However, looking at the project structure, item_store.go etc only have PostgresStore methods.
// If common.go was removed, maybe it also contained InMemStore implementation.

func (s *InMemStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items, nil
}

func (s *InMemStore) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	item, ok := s.items[id]
	if !ok {
		return nil, fmt.Errorf("item not found")
	}
	return item, nil
}

func (s *InMemStore) CreateItem(ctx context.Context, item *models.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
	return nil
}

func (s *InMemStore) UpdateItem(ctx context.Context, item *models.Item) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.items[item.ID] = item
	return nil
}

func (s *InMemStore) DeleteItem(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.items, id)
	return nil
}

func (s *InMemStore) CreateUser(ctx context.Context, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if user.ID == 0 {
		user.ID = len(s.users) + 1
	}
	s.users[user.ID] = user
	return nil
}

func (s *InMemStore) GetUser(ctx context.Context, id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.users[id], nil
}

func (s *InMemStore) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, u := range s.users {
		if u.Username == username {
			return u, nil
		}
	}
	return nil, nil
}

func (s *InMemStore) UpdateUser(ctx context.Context, user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.users[user.ID] = user
	return nil
}

func (s *InMemStore) DeleteUser(ctx context.Context, id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.users, id)
	return nil
}

func (s *InMemStore) ListUsers(ctx context.Context) ([]*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users := make([]*models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users, nil
}

func (s *InMemStore) CreateSession(ctx context.Context, session *models.Session) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.sessions[session.ID] = session
	return nil
}

func (s *InMemStore) GetSession(ctx context.Context, id string) (*models.Session, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.sessions[id], nil
}

func (s *InMemStore) DeleteSession(ctx context.Context, id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.sessions, id)
	return nil
}

func (s *InMemStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.carts[userID], nil
}

func (s *InMemStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.carts[cart.UserID] = cart
	return nil
}

func (s *InMemStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart, ok := s.carts[userID]
	if !ok {
		return false, nil
	}
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items[i].Quantity = quantity
			return true, nil
		}
	}
	return false, nil
}

func (s *InMemStore) AddToCart(ctx context.Context, userID int, item models.LineItem) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart, ok := s.carts[userID]
	if !ok {
		cart = &models.Cart{UserID: userID, Items: []models.LineItem{}}
		s.carts[userID] = cart
	}
	found := false
	for i, it := range cart.Items {
		if it.ItemID == item.ItemID {
			cart.Items[i].Quantity += item.Quantity
			found = true
			break
		}
	}
	if !found {
		cart.Items = append(cart.Items, item)
	}
	return nil
}

func (s *InMemStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	cart, ok := s.carts[userID]
	if !ok {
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

func (s *InMemStore) DeleteUserCart(ctx context.Context, userID int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	order := &models.Order{
		ID:     len(s.orders) + 1,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	s.orders[order.ID] = order
	return order, nil
}

func (s *InMemStore) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.orders[id], nil
}

func (s *InMemStore) GetOrdersByUserID(ctx context.Context, userID int) ([]*models.Order, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	var orders []*models.Order
	for _, o := range s.orders {
		if o.UserID == userID {
			orders = append(orders, o)
		}
	}
	return orders, nil
}

func (s *InMemStore) UpdateOrderStatus(ctx context.Context, id int, status string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if o, ok := s.orders[id]; ok {
		o.Status = status
	}
	return nil
}

func (s *InMemStore) DecrementStock(ctx context.Context, itemID int, quantity int) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if it, ok := s.items[itemID]; ok {
		it.Stock -= quantity
	}
	return nil
}
