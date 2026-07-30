package store

import (
	"checkout-api/models"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

// Implement in-memory Store with NewStore() constructor.
// Seed data: Laptop (120000), Mouse (2500), Keyboard (8000) — prices in cents.
// Methods: GetItems(), GetItem(id int), CreateOrder(userID int, items []models.LineItem, total int, status string)

// 1.  fix hardcoded numbers to consts

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	NextOrderId int
	Carts       map[int]*models.Cart
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		NextOrderId: 1,
		Carts:       make(map[int]*models.Cart),
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Price:       120000,
		StockSize:   100,
		Category:    "sport",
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

	return store
}

func (store *Store) GetItems(category, sortBy string) []*models.Item {
	filteredItems := make([]*models.Item, 0)

	// filtering
	for _, item := range store.Items {
		if strings.EqualFold(item.Category, category) || category == "" {
			filteredItems = append(filteredItems, item)
			fmt.Print(item.Category)
			fmt.Print(category)
		}
	}
	//sorting
	if sortBy == "price" {
		sort.Slice(filteredItems, func(i, j int) bool {
			return filteredItems[i].Price < filteredItems[j].Price
		})
	}
	return filteredItems
}
func (store *Store) GetItem(id int) *models.Item {
	item := store.Items[id]
	return item
}

func (store *Store) mockPayment() error {
	if rand.Float32() < 0.5 {
		return errors.New("payment service is unavailable")
	}
	return nil
}
func (store *Store) processPaymentWithRetry() error {
	maxTry := 3
	backOffTime := 100 * time.Millisecond

	for i := 0; i <= maxTry; i++ {
		err := store.mockPayment()
		if err == nil {
			fmt.Print("Payment is successfull  ", i, backOffTime)
			return nil
		}

		fmt.Print("Payment is unsuccessful  ", i, backOffTime)
		time.Sleep(backOffTime)
		backOffTime *= 2
	}
	fmt.Print("Maximum number of tries reached ")
	return errors.New("Maximum number of tries reached  ")

}

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	status string) (*models.Order, error) {

	totalPrice := 0
	var lineItems []models.LineItem

	for _, item := range items {
		storeItem, exists := store.Items[item.ItemID]

		if !exists {
			return nil, errors.New("Items are not available")
		}
		lineItem := models.LineItem{
			ItemID:   storeItem.ID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		}
		lineItems = append(lineItems, lineItem)
		totalPrice += lineItem.Quantity * lineItem.Price
	}
	if len(lineItems) == 0 {
		return nil, errors.New("Cart is empty")
	}
	err := store.processPaymentWithRetry()
	if err != nil {
		return nil, err
	}
	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     userID,
		Items:      lineItems,
		TotalPrice: totalPrice,
		Status:     status,
	}
	store.Orders[order.ID] = order
	store.NextOrderId++
	return order, nil
}

func (store *Store) GetOrderHistory(id int) []*models.Order {
	var userOrders []*models.Order
	for _, item := range store.Orders {
		if item.UserID == id {
			userOrders = append(userOrders, item)
		}
	}
	if len(userOrders) == 0 {
		return nil
	}
	return userOrders
}
func (s *Store) CreateUserCart(cart *models.Cart) {
	s.Carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	if c, ok := s.Carts[userID]; ok {
		return c
	}
	return nil
}
