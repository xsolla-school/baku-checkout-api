package store

import (
	"checkout-api/models"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Users       map[int]*models.User
	NextOrderId int
	Carts       map[int]*models.Cart
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Users:       make(map[int]*models.User),
		NextOrderId: 1,
		Carts:       make(map[int]*models.Cart),
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "Electronics",
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Price:       2500,
		StockSize:   100,
		Category:    "Electronics",
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Price:       8000,
		StockSize:   100,
		Category:    "Electronics",
	}
	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Book",
		Description: "Book",
		Price:       300,
		StockSize:   10,
		Category:    "Stationary",
	}

	store.Users[1] = &models.User{
		ID:        1,
		FirstName: "Aynur",
		LastName:  "Nazarli",
	}
	store.Users[2] = &models.User{
		ID:        2,
		FirstName: "Lala",
		LastName:  "Alimova",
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
func (store *Store) GetUsers() []*models.User {
	users := make([]*models.User, 0, len(store.Users))
	for _, user := range store.Users {
		users = append(users, user)
	}
	return users
}
func (store *Store) GetOrdersByUserId(userId int) []*models.Order {
	_, exists := store.Users[userId]
	if !exists {
		return nil
	}
	orders := make([]*models.Order, 0, len(store.Orders))
	for _, order := range store.Orders {
		if order.UserID == userId {
			orders = append(orders, order)
		}
	}
	return orders
}

func (store *Store) GetItemById(id int) *models.Item {
	item, exists := store.Items[id]
	if !exists {
		return nil
	}
	return item
}
func (store *Store) GetItemsByCategory(category string) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		if item.Category == category {
			items = append(items, item)
		}
	}

	return items
}

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	total int,
	status string) *models.Order {
	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      items,
		TotalPrice: total,
		Status:     status,
		CreatedAt:  time.Now(),
	}
	store.Orders[order.ID] = order
	store.NextOrderId++
	return order
}
func (store *Store) CreateUserCart(cart *models.Cart) {
	store.Carts[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	cart, ok := store.Carts[userID]
	if !ok {
		return nil
	}

	if time.Since(cart.LastActivityAt) >= 30*time.Minute {
		delete(store.Carts, userID)
		return nil
	}

	cart.LastActivityAt = time.Now()

	return cart
}

func (store *Store) UpdateCartItemQuantity(userID int, itemId int, quantity int) *models.Cart {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemId {
			cart.Items[i].Quantity = quantity
			return cart
		}
	}
	return nil
}

func (store *Store) RemoveCartItem(userID int, itemID int) *models.Cart {
	cart := store.GetUserCart(userID)
	if cart == nil {
		return nil
	}

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			if len(cart.Items) == 0 {
				delete(store.Carts, userID)
				return nil
			}

			return cart
		}
	}

	return nil
}
func (store *Store) DeleteUserCart(userID int) {
	delete(store.Carts, userID)
}
