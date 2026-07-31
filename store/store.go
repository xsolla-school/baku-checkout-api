package store

import (
	"checkout-api/models"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items       map[int]*models.Item //a map whose keys are int IDs and whose values are pointers to models.Item.
	Orders      map[int]*models.Order
	Users       map[int]*models.User
	NextOrderId int
	Carts       map[int]*models.Cart
	Idempotency map[string]*models.IdempotencyRecord
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Users:       make(map[int]*models.User),
		Carts:       make(map[int]*models.Cart),
		Idempotency: make(map[string]*models.IdempotencyRecord),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Krem",
		Description: "Uz kremi",
		Category:    "beauty",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "electronics",
		Price:       8000,
		StockSize:   100,
	}

	return store
}

func (store *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
}
func (store *Store) GetItem(id int) *models.Item {
	return store.Items[id]
}

func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
	}
	store.Orders[store.NextOrderId] = order
	store.NextOrderId++
	return order

}

func (store *Store) GetUser(id int) *models.User {
	for _, user := range store.Users {
		if user.ID == id {
			return user
		}
	}
	return nil
}

func (store *Store) CreateUser(id int, name string, age int) *models.User {

	user := &models.User{
		ID:   id,
		Name: name,
		Age:  age,
	}

	store.Users[id] = user
	return user
}

func (store *Store) GetUsersOrders(userId int) []*models.Order {
	userOrders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userId {
			userOrders = append(userOrders, order)

		}
	}
	return userOrders

}

func (s *Store) CreateUserCart(cart *models.Cart) {
	s.Carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := s.Carts[userID]; ok {
		return c
	}
	return nil
}

func (s *Store) DeleteUserCart(userID int) {
	delete(s.Carts, userID)
}

func (s *Store) GetIdempotency(key string) *models.IdempotencyRecord {
	record, ok := s.Idempotency[key]
	if !ok {
		return nil
	}
	if time.Since(record.CreatedAt) > 24*time.Hour {
		delete(s.Idempotency, key)
		return nil
	}
	return record
}

func (s *Store) SaveIdempotency(record *models.IdempotencyRecord,
) {
	s.Idempotency[record.Key] = record
}
