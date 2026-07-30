package store

import (
	"checkout-api/models"
	"errors"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Users       map[int]*models.User
	NextOrderId int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Users:       make(map[int]*models.User),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Category:    "Electronics",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Category:    "IT",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    "IT",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
	}

	store.Users[1] = &models.User{
		ID:   1,
		Name: "Dante",
	}
	store.Users[2] = &models.User{
		ID:   2,
		Name: "Vergil",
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

func (store *Store) GetItem(id int) (*models.Item, error) {
	item, ok := store.Items[id]
	if ok == false {
		return nil, errors.New("item not found")
	}
	return item, nil
}

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status string) *models.Order {

	orderId := store.NextOrderId
	order := models.Order{ID: orderId, UserID: userID, Items: items, TotalPrice: total, Status: status}
	store.Orders[orderId] = &order
	for _, i := range items {
		store.Users[userID].LineItems = append(store.Users[userID].LineItems, i)
	}
	store.NextOrderId++
	return &order
}

func (store *Store) GetUserOrders(id int) ([]*models.LineItem, error) {
	user, ok := store.Users[id]
	if ok == false {
		return nil, errors.New("user not found")
	}
	ptrLineItems := make([]*models.LineItem, len(user.LineItems))
	for i := range ptrLineItems {
		ptrLineItems[i] = &user.LineItems[i]
	}
	return ptrLineItems, nil
}
