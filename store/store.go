package store

import (
	"cmp"
	"slices"
	"strings"

	"checkout-api/models"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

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
		Category:    "electronics",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "accessories",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "accessories",
		Price:       8000,
		StockSize:   100,
	}

	return store
}

func (store *Store) GetItems(filter models.ItemFilter) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		if filter.Category == "" || strings.EqualFold(item.Category, filter.Category) {
			items = append(items, item)
		}
	}

	switch filter.SortBy {
	case "name":
		slices.SortFunc(items, func(a, b *models.Item) int {
			return strings.Compare(a.Name, b.Name)
		})
	case "price":
		slices.SortFunc(items, func(a, b *models.Item) int {
			return cmp.Compare(a.Price, b.Price)
		})
	default:
		slices.SortFunc(items, func(a, b *models.Item) int {
			return cmp.Compare(a.ID, b.ID)
		})
	}

	return items
}

func (store *Store) GetItemById(id int) *models.Item {

	return store.Items[id]
}

func (store *Store) CreateOrder(
	userID int,
	lineItems []models.LineItem,
	totalPrice int,
	status string) *models.Order {

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      lineItems,
		TotalPrice: totalPrice,
		Status:     status,
	}

	store.Orders[store.NextOrderId] = order
	store.NextOrderId++

	return order

}

func (store *Store) GetOrderHistory(userID int) []*models.Order {
	orders := make([]*models.Order, 0, len(store.Orders))
	for _, order := range store.Orders {
		if userID == order.UserID {
			orders = append(orders, order)
		}
	}
	return orders
}
