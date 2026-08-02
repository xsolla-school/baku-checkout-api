package store

import (
	"checkout-api/models"
	"slices"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items           map[int]*models.Item
	Orders          map[int]*models.Order
	Users           []int
	Carts           map[int]*models.Cart
	IdempotencyKeys map[string]models.IdempotencyKey
	NextOrderId     int
}

func NewStore() *Store {
	store := &Store{
		Items:           make(map[int]*models.Item),
		Orders:          make(map[int]*models.Order),
		Users:           make([]int, 0),
		Carts:           make(map[int]*models.Cart),
		IdempotencyKeys: make(map[string]models.IdempotencyKey),
		NextOrderId:     1,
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
		Category:    "Electronics",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    "Electronics",
		Description: "Keyboard",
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
	if item, ok := store.Items[id]; ok == false {
		return nil
	} else {
		return item
	}
}

func (store *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {

	orderId := store.NextOrderId
	order := models.Order{ID: orderId, UserID: userID, Items: items, TotalPrice: total, Status: status}
	store.Orders[orderId] = &order
	store.Users = append(store.Users, userID)
	store.NextOrderId++
	return &order
}

func (store *Store) GetUserOrders(userID int) []*models.LineItem {
	lineItems := make([]*models.LineItem, 0, len(store.Orders))
	if !slices.Contains(store.Users, userID) {
		return nil
	}

	for _, order := range store.Orders {
		if order.UserID == userID {
			for i := range order.Items {
				lineItems = append(lineItems, &order.Items[i])
			}
		}
	}
	return lineItems
}

func (store *Store) CreateUserCart(cart *models.Cart) {
	store.Carts[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := store.Carts[userID]; ok {
		return c
	}
	return nil
}

func (store *Store) UpdateQuantityOfCartItem(userID int, itemID int, quantity int) *models.Cart {
	c := store.GetUserCart(userID)
	if c == nil {
		return nil
	}
	for i, item := range c.Items {
		if item.ItemID == itemID {
			c.Items[i].Quantity = quantity
		}
	}
	return c
}

func (store *Store) RemoveItemFromCart(userID int, itemID int) bool {
	c, ok := store.Carts[userID]
	if !ok {
		return false
	}
	for i, item := range c.Items {
		if item.ItemID == itemID {
			c.Items = slices.Delete(c.Items, i, i+1)
		}
	}
	if len(c.Items) == 0 {
		delete(store.Carts, userID)
	}
	return true
}

func (store *Store) PlaceOrder(key string, userID int) *models.Cart {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}
	delete(store.Carts, userID)
	store.IdempotencyKeys[key] = models.IdempotencyKey{Body: cart, Time: time.Now()}
	return cart
}

func (store *Store) CheckIdempotencyKey(key string) int {
	ik, ok := store.IdempotencyKeys[key]
	if !ok {
		return 0
	} else if ik.Time.Add(24 * time.Hour).Before(time.Now()) { //expired
		delete(store.IdempotencyKeys, key)
		return 1
	}
	return 2
}

func (store *Store) GetCachedData(key string) *models.Cart {
	ik, _ := store.IdempotencyKeys[key]
	return ik.Body
}
