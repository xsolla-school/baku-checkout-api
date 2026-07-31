package store

import (
	"checkout-api/models"
	"fmt"
	"time"
)

type idempotencyStruct struct {
	Order      *models.Order
	expiration time.Time
}

// Store is an in-memory store for items and orders.
type Store struct {
	items           map[int]*models.Item
	orders          map[int]*models.Order
	nextOrderID     int
	carts           map[int]*models.Cart
	idempotencyKeys map[string]*idempotencyStruct
}

// NewStore creates a Store pre-loaded with seed data.
func NewStore() *Store {
	s := &Store{
		items:           make(map[int]*models.Item),
		orders:          make(map[int]*models.Order),
		nextOrderID:     1,
		carts:           make(map[int]*models.Cart),
		idempotencyKeys: make(map[string]*idempotencyStruct),
	}

	s.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	s.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	s.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}
	s.items[4] = &models.Item{
		ID:          4,
		Name:        "Monitor",
		Description: "27-inch 4K UHD display",
		Price:       35000, // $350.00
		Stock:       20,
	}
	s.items[5] = &models.Item{
		ID:          5,
		Name:        "Headphones",
		Description: "Noise-canceling wireless headphones",
		Price:       15000, // $150.00
		Stock:       40,
	}
	s.items[6] = &models.Item{
		ID:          6,
		Name:        "USB-C Hub",
		Description: "7-in-1 USB-C multiport adapter",
		Price:       4500, // $45.00
		Stock:       75,
	}
	s.items[7] = &models.Item{
		ID:          7,
		Name:        "Webcam",
		Description: "1080p HD streaming webcam with microphone",
		Price:       6000, // $60.00
		Stock:       30,
	}
	s.items[8] = &models.Item{
		ID:          8,
		Name:        "Desk Mat",
		Description: "Extended anti-slip gaming mouse pad",
		Price:       2000, // $20.00
		Stock:       100,
	}

	return s
}

// GetItems returns all available items.
func (s *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items
}

// GetItem returns a single item by ID, or nil if not found.
func (s *Store) GetItemByID(id int) *models.Item {
	return s.items[id]
}

// CreateOrder creates a new order and returns it.
func (s *Store) CreateOrder(idempotencyKey string, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	orderResponse := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	exist, ok := s.idempotencyKeys[idempotencyKey]
	if ok {
		if time.Now().Before(exist.expiration) {
			if exist.Order == orderResponse {
				return nil, fmt.Errorf("Conflict occured")
			}
			return exist.Order, nil
		}
		delete(s.idempotencyKeys, idempotencyKey)
	}

	s.orders[orderResponse.ID] = orderResponse
	s.nextOrderID++

	s.idempotencyKeys[idempotencyKey] = &idempotencyStruct{
		Order:      orderResponse,
		expiration: time.Now().Add(24 * time.Hour),
	}
	return orderResponse, nil
}

func (s *Store) CreateUserCart(cart *models.Cart) {
	s.carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	c, ok := s.carts[userID]
	if !ok {
		return nil
	}
	if time.Since(c.UpdatedAt) > 30*time.Minute {
		delete(s.carts, userID)
		return nil
	}
	return c
}

func (s *Store) UpdateCartQuantity(userCart *models.Cart, itemID, quantity int) *models.Cart {

	for index := range userCart.Items {
		if userCart.Items[index].ItemID == itemID {
			userCart.Items[index].Quantity = quantity
			userCart.UpdatedAt = time.Now()
		}
	}

	return userCart
}

func (s *Store) DeleteItem(itemID int, userID int) string {
	userCartCurrent, ok := s.carts[userID]
	if !ok {
		return ""
	}

	afterDeleteList := make([]models.LineItem, 0, len(userCartCurrent.Items))
	for _, lineItem := range userCartCurrent.Items {
		if lineItem.ItemID != itemID {
			afterDeleteList = append(afterDeleteList, lineItem)
		}
	}
	if len(afterDeleteList) == 0 {
		delete(s.carts, userID)
	}
	userCartCurrent.Items = afterDeleteList
	return "Item deleted"
}

func (s *Store) DeleteCart(userID int) (string, error) {
	if s.carts[userID] == nil {
		return "Cart not found", fmt.Errorf("cart not found")
	}
	delete(s.carts, userID)
	return "Cart deleted", nil
}
