package store

import (
	"checkout-api/model"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []model.LineItem, total int, status string)

type Store struct {
	Items       map[int]*model.Item //a map whose keys are int IDs and whose values are pointers to model.Item.
	Orders      map[int]*model.Order
	Users       map[int]*model.User
	NextOrderId int
	Carts       map[int]*model.Cart
	Idempotency map[string]*model.IdempotencyRecord
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*model.Item),
		Orders:      make(map[int]*model.Order),
		Users:       make(map[int]*model.User),
		Carts:       make(map[int]*model.Cart),
		Idempotency: make(map[string]*model.IdempotencyRecord),
		NextOrderId: 1,
	}

	store.Items[1] = &model.Item{
		ID:          1,
		Name:        "Krem",
		Description: "Uz kremi",
		Category:    "beauty",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &model.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &model.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "electronics",
		Price:       8000,
		StockSize:   100,
	}

	return store
}

func (store *Store) GetItems() []*model.Item {
	items := make([]*model.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
}
func (store *Store) GetItem(id int) *model.Item {
	return store.Items[id]
}

func (store *Store) CreateOrder(userID int, items []model.LineItem, total int, status string) *model.Order {

	order := &model.Order{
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

func (store *Store) GetUser(id int) *model.User {
	for _, user := range store.Users {
		if user.ID == id {
			return user
		}
	}
	return nil
}

func (store *Store) CreateUser(id int, name string, age int) *model.User {

	user := &model.User{
		ID:   id,
		Name: name,
		Age:  age,
	}

	store.Users[id] = user
	return user
}

func (store *Store) GetUsersOrders(userId int) []*model.Order {
	userOrders := make([]*model.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userId {
			userOrders = append(userOrders, order)

		}
	}
	return userOrders

}

func (s *Store) CreateUserCart(cart *model.Cart) {
	s.Carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *model.Cart {
	if c, ok := s.Carts[userID]; ok {
		return c
	}

	return nil
}

func (s *Store) DeleteUserCart(userID int) {
	delete(s.Carts, userID)
}

func (s *Store) GetIdempotency(key string) *model.IdempotencyRecord {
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

func (s *Store) SaveIdempotency(record *model.IdempotencyRecord,
) {
	s.Idempotency[record.Key] = record
}
