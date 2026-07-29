package store

import "checkout-api/models"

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
		NextOrderId: 4,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
		Category:    "electronics",
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
		Category:    "electronics",
	}

	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "T-short",
		Description: "T-short",
		Price:       12000,
		StockSize:   100,
		Category:    "clothes",
	}

	store.Items[5] = &models.Item{
		ID:          5,
		Name:        "shorts",
		Description: "shorts",
		Price:       3500,
		StockSize:   100,
		Category:    "clothes",
	}

	store.Orders[1] = &models.Order{
		ID:         1,
		UserID:     1,
		TotalPrice: 120000,
		Status:     "paid",
		Items: []*models.LineItem{
			{
				ItemID:   1,
				Quantity: 1,
				Price:    120000,
			},
		},
	}

	store.Orders[2] = &models.Order{
		ID:         2,
		UserID:     1,
		TotalPrice: 10500,
		Status:     "paid",
		Items: []*models.LineItem{
			{
				ItemID:   2,
				Quantity: 1,
				Price:    2500,
			},
			{
				ItemID:   3,
				Quantity: 1,
				Price:    8000,
			},
		},
	}

	store.Orders[3] = &models.Order{
		ID:         3,
		UserID:     2,
		TotalPrice: 2500,
		Status:     "pending",
		Items: []*models.LineItem{
			{
				ItemID:   2,
				Quantity: 1,
				Price:    2500,
			},
		},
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
	item := store.Items[id]
	return item
}

func (store *Store) CreateOrder(userID int,
	items []*models.LineItem,
	total int,
	status string) *models.Order {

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

func (store *Store) GetOrdersByUserId(userId int) []*models.Order {
	userOrders := make([]*models.Order, 0, len(store.Orders))
	for _, order := range store.Orders {
		if order.UserID == userId {
			userOrders = append(userOrders, order)
		}
	}

	return userOrders
}

func (store *Store) GetOrderById(id int) *models.Order {
	order := store.Orders[id]
	return order
}
