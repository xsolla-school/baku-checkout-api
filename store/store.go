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
		Price:       1000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Category:    "Electronics",
		Description: "Mouse",
		Price:       200,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    "Electronics",
		Description: "Keyboard",
		Price:       500,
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
	store.Users = append(store.Users, cart.UserID)
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := store.Carts[userID]; ok && c.UpdatedAt.Add(30*time.Minute).After(time.Now()) {
		return c
	}
	delete(store.Carts, userID)
	return nil
}

func (store *Store) UpdateQuantityOfCartItem(userID int, itemID int, quantity int) (*models.Cart, int) {
	c := store.GetUserCart(userID)
	if c == nil {
		return nil, 0
	}
	if !store.CheckIfItemExists(userID, itemID) {
		return nil, 1
	}
	for i, item := range c.Items {
		if item.ItemID == itemID {
			if c.Items[i].Quantity > quantity {
				c.Total += (quantity - c.Items[i].Quantity) * c.Items[i].Price
			} else {
				c.Total -= (c.Items[i].Quantity - quantity) * c.Items[i].Price
			}
			c.Items[i].Quantity = quantity
		}
	}
	c.UpdatedAt = time.Now()
	return c, 2
}

func (store *Store) RemoveItemFromCart(userID int, itemID int) int {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return 0
	}
	lenItems := len(cart.Items)
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Total -= item.Price * item.Quantity
			cart.Items = slices.Delete(cart.Items, i, i+1)
		}
	}
	if len(cart.Items) == lenItems {
		return 1
	}
	cart.UpdatedAt = time.Now()
	if len(cart.Items) == 0 {
		delete(store.Carts, userID)
	}
	return 2
}

func (store *Store) PlaceOrder(key string, userID int) *models.Cart {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}
	delete(store.Carts, userID)
	store.IdempotencyKeys[key] = models.IdempotencyKey{Body: cart, Time: time.Now()}
	store.CreateOrder(userID, cart.Items, 0, "paid")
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

func (store *Store) CheckIfItemExists(userID int, itemID int) bool {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return false
	}
	items := cart.Items
	for _, item := range items {
		if item.ItemID == itemID {
			return true
		}
	}
	return false
}
