package store

import "checkout-api/models"

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Cart        map[int]*models.Cart
	NextOrderId int
}

//added a few new store items and categorized them

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Cart:        make(map[int]*models.Cart),
		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Business Laptop",
		Category:    "Electronics",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Gaming Mouse",
		Category:    "Electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Mechanical Keyboard",
		Category:    "Electronics",
		Price:       8000,
		StockSize:   100,
	}

	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Fridge",
		Description: "Modern Fridge",
		Category:    "Appliances",
		Price:       2500,
		StockSize:   100,
	}

	store.Items[5] = &models.Item{
		ID:          5,
		Name:        "Fridge",
		Description: "Modern Fridge",
		Category:    "Appliances",
		Price:       2500,
		StockSize:   100,
	}

	store.Items[6] = &models.Item{
		ID:          6,
		Name:        "Smartphone",
		Description: "Flagship Smartphone",
		Category:    "Electronics",
		Price:       850000,
		StockSize:   45,
	}
	store.Items[7] = &models.Item{
		ID:          7,
		Name:        "Headphones",
		Description: "Noise-Cancelling Headphones",
		Category:    "Electronics",
		Price:       150000,
		StockSize:   80,
	}
	store.Items[8] = &models.Item{
		ID:          8,
		Name:        "Monitor",
		Description: "Ultra HD Monitor",
		Category:    "Electronics",
		Price:       220000,
		StockSize:   60,
	}
	store.Items[9] = &models.Item{
		ID:          9,
		Name:        "Blender",
		Description: "Power Blender",
		Category:    "Appliances",
		Price:       35000,
		StockSize:   40,
	}
	store.Items[10] = &models.Item{
		ID:          10,
		Name:        "Coffee Maker",
		Description: "Programmable Coffee Maker",
		Category:    "Appliances",
		Price:       60000,
		StockSize:   35,
	}
	store.Items[11] = &models.Item{
		ID:          11,
		Name:        "Microwave",
		Description: "Compact Microwave Oven",
		Category:    "Appliances",
		Price:       100000,
		StockSize:   25,
	}
	store.Items[12] = &models.Item{
		ID:          12,
		Name:        "Sofa",
		Description: "Comfort Sofa",
		Category:    "Furniture",
		Price:       400000,
		StockSize:   15,
	}
	store.Items[13] = &models.Item{
		ID:          13,
		Name:        "Chair",
		Description: "Ergonomic Office Chair",
		Category:    "Furniture",
		Price:       120000,
		StockSize:   50,
	}
	store.Items[14] = &models.Item{
		ID:          14,
		Name:        "Desk",
		Description: "Work Desk",
		Category:    "Furniture",
		Price:       180000,
		StockSize:   30,
	}
	store.Items[15] = &models.Item{
		ID:          15,
		Name:        "Lamp",
		Description: "Modern Desk Lamp",
		Category:    "Home",
		Price:       50000,
		StockSize:   70,
	}

	return store
}

func (store *Store) GetItem(id int) *models.Item {
	if item, ok := store.Items[id]; ok {
		return item
	}
	return nil
}

func (store *Store) CreateItem(item *models.Item) {
	if item == nil {
		return
	}
	store.Items[item.ID] = item
}

func (store *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		items = append(items, item)
	}
	return items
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

func (store *Store) GetOrdersByUserID(userID int) []*models.Order {
	orders := make([]*models.Order, 0)
	for _, order := range store.Orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) CreateUserCart(cart *models.Cart) {
	if cart == nil {
		return
	}
	store.Cart[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	if cart, ok := store.Cart[userID]; ok {
		return cart
	}
	return nil
}
