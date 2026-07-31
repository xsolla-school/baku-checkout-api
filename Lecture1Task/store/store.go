package store

import (
	"checkout-api/models"
	"cmp"
	"fmt"
	"slices"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItemByID(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	NextOrderId int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "Computer",
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
		Category:    "Electronic",
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
		Category:    "Electronic",
	}

	return store
}

func (store *Store) GetItems(category string, sort string) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))

	for _, item := range store.Items {
		if item.Category == category || category == "" {
			items = append(items, item)
		}
	}
	slices.SortFunc(items, func(i, j *models.Item) int {
		switch {
		case sort == "priceAsc":
			return cmp.Compare(i.Price, j.Price)
		case sort == "priceDesc":
			return cmp.Compare(j.Price, i.Price)
		default:
			return cmp.Compare(j.ID, i.ID)

		}
	})

	return items
}

func (store *Store) GetItemByID(id int) *models.Item {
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
	store.Orders[order.ID] = order
	store.NextOrderId++
	return order
}

func (store *Store) GetOrderByUserId(userID int) ([]*models.Order, error) {

	var orders []*models.Order

	for _, order := range store.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	if len(orders) == 0 {
		return []*models.Order{}, fmt.Errorf("no orders found for user %d", userID)
	}
	return orders, nil
}
