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
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Category:    models.ItemCategoryElectronics,
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Category:    models.ItemCategoryElectronics,
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    models.ItemCategoryElectronics,
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
	}

	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "T-Shirt",
		Category:    models.ItemCategoryClothes,
		Description: "T-Shirt",
		Price:       1500,
		StockSize:   200,
	}
	store.Items[5] = &models.Item{
		ID:          5,
		Name:        "Jeans",
		Category:    models.ItemCategoryClothes,
		Description: "Jeans",
		Price:       4500,
		StockSize:   150,
	}
	store.Items[6] = &models.Item{
		ID:          6,
		Name:        "Jacket",
		Category:    models.ItemCategoryClothes,
		Description: "Jacket",
		Price:       9000,
		StockSize:   80,
	}

	store.Items[7] = &models.Item{
		ID:          7,
		Name:        "Coffee",
		Category:    models.ItemCategoryFood,
		Description: "Coffee",
		Price:       1200,
		StockSize:   300,
	}
	store.Items[8] = &models.Item{
		ID:          8,
		Name:        "Chocolate",
		Category:    models.ItemCategoryFood,
		Description: "Chocolate",
		Price:       800,
		StockSize:   250,
	}
	store.Items[9] = &models.Item{
		ID:          9,
		Name:        "Pasta",
		Category:    models.ItemCategoryFood,
		Description: "Pasta",
		Price:       600,
		StockSize:   200,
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

func (store *Store) GetItemsByCategory(category string) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		if string(item.Category) == category {
			items = append(items, item)
		}
	}
	return items
}

func (store *Store) GetItem(id int) *models.Item {
	return store.Items[id]
}
func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status models.OrderStatus) *models.Order {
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

func (store *Store) GetOrdersByUserId(userID int) []*models.Order {
	res := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userID {
			res = append(res, order)
		}
	}
	return res
}
