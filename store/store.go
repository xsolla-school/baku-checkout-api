package store

import (
	"checkout-api/models"
)

// Store - sadə daxili yaddaş əsaslı məhsul və sifariş saxlancı.
type Store struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	carts       map[int]*models.Cart
	nextOrderID int
}

// NewStore ilkin məlumatlarla yeni Store obyekti yaradır.
func NewStore() *Store {
	storeInstance := &Store{
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		carts:       make(map[int]*models.Cart),
		nextOrderID: 1,
	}

	storeInstance.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	storeInstance.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	storeInstance.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return storeInstance
}

// GetItems bütün mövcud məhsulları qaytarır.
func (s *Store) GetItems() []*models.Item {
	itemList := make([]*models.Item, 0, len(s.items))
	for _, itm := range s.items {
		itemList = append(itemList, itm)
	}
	return itemList
}

// GetItem ID-ə görə tək bir məhsul tapır, tapılmadıqda nil qaytarır.
func (s *Store) GetItem(id int) *models.Item {
	return s.items[id]
}

// CreateOrder yeni sifariş yaradır və onu əlavə edib qaytarır.
func (s *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	newOrder := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	s.orders[newOrder.ID] = newOrder
	s.nextOrderID++

	return newOrder
}

func (s *Store) CreateUserCart(cart *models.Cart) {
	s.carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	if userCart, found := s.carts[userID]; found {
		return userCart
	}
	return nil
}
