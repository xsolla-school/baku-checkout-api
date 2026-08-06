package store

import (
	"checkout-api/models"
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// InMemStore - yaddaşda işləyən məhsul və sifariş saxlancı.
type InMemStore struct {
	items       map[int]*models.Item
	orders      map[int]*models.Order
	carts       map[int][]models.Cart
	users       map[string]models.User
	nextOrderID int
	nextUserID  int
}

// NewInMemStore ilkin məlumatlarla (seed data) yeni saxlanc yaradır.
func NewInMemStore() *InMemStore {
	storeInstance := &InMemStore{
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		carts:       make(map[int][]models.Cart),
		users:       make(map[string]models.User),
		nextOrderID: 1,
		nextUserID:  1,
	}

	storeInstance.items[1] = &models.Item{ID: 1, Name: "Laptop", Description: "A fast laptop", Price: 120000, Stock: 10}
	storeInstance.items[2] = &models.Item{ID: 2, Name: "Mouse", Description: "Wireless mouse", Price: 2500, Stock: 50}
	storeInstance.items[3] = &models.Item{ID: 3, Name: "Keyboard", Description: "Mechanical keyboard", Price: 8000, Stock: 30}

	return storeInstance
}

func (s *InMemStore) GetItems(_ context.Context) ([]*models.Item, error) {
	itemList := make([]*models.Item, 0, len(s.items))
	for _, itm := range s.items {
		itemList = append(itemList, itm)
	}
	return itemList, nil
}

func (s *InMemStore) GetItem(_ context.Context, id int) (*models.Item, error) {
	return s.items[id], nil
}

func (s *InMemStore) CreateOrder(_ context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	newOrder := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}

	s.orders[newOrder.ID] = newOrder
	s.nextOrderID++

	return newOrder, nil
}

func (s *InMemStore) UpdateOrderStatus(_ context.Context, orderID int, status string) error {
	targetOrder, found := s.orders[orderID]
	if !found {
		return fmt.Errorf("order %d not found", orderID)
	}
	targetOrder.Status = status
	return nil
}

func (s *InMemStore) UpsertCartItem(_ context.Context, userID int, itemID int, quantity int) error {
	userCart := s.carts[userID]
	for idx := range userCart {
		if userCart[idx].ItemID == itemID {
			userCart[idx].Quantity = quantity
			return nil
		}
	}

	s.carts[userID] = append(s.carts[userID], models.Cart{
		UserID:   userID,
		ItemID:   itemID,
		Quantity: quantity,
	})
	return nil
}

func (s *InMemStore) GetUserCart(_ context.Context, userID int) ([]models.CartItem, error) {
	var cartEntries []models.CartItem

	for _, cartEntry := range s.carts[userID] {
		product, exists := s.items[cartEntry.ItemID]
		if !exists {
			continue
		}

		cartEntries = append(cartEntries, models.CartItem{
			ID:          product.ID,
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Stock:       product.Stock,
			CreatedAt:   product.CreatedAt,
			Quantity:    cartEntry.Quantity,
		})
	}

	return cartEntries, nil
}

func (s *InMemStore) DeleteUserCart(_ context.Context, userID int) error {
	delete(s.carts, userID)
	return nil
}

func (s *InMemStore) RemoveCartItem(_ context.Context, userID int, itemID int) error {
	userCart := s.carts[userID]
	for idx, cartElem := range userCart {
		if cartElem.ItemID == itemID {
			s.carts[userID] = append(userCart[:idx], userCart[idx+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item %d not found in cart", itemID)
}

func (s *InMemStore) SaveUser(_ context.Context, email string, hash []byte) error {
	if _, alreadyExists := s.users[email]; alreadyExists {
		return fmt.Errorf("user %s already exists", email)
	}

	s.users[email] = models.User{
		ID:    s.nextUserID,
		Email: email,
		Hash:  hash,
	}
	s.nextUserID++

	return nil
}

func (s *InMemStore) FindUserByEmail(_ context.Context, email string) (models.User, error) {
	usr, found := s.users[email]
	if !found {
		return models.User{}, pgx.ErrNoRows
	}
	return usr, nil
}
