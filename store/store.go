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

type IdempotencyRecord struct {
	RequestBody  string
	StatusCode   int
	ResponseBody []byte
}
type Store struct {
	Items              map[int]*models.Item
	Orders             map[int]*models.Order
	NextOrderId        int
	Carts              map[int]*models.Cart
	IdempotencyRecords map[string]*IdempotencyRecord
}

func NewStore() *Store {
	store := &Store{
		Items:              make(map[int]*models.Item),
		Orders:             make(map[int]*models.Order),
		NextOrderId:        1,
		Carts:              make(map[int]*models.Cart),
		IdempotencyRecords: make(map[string]*IdempotencyRecord),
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
			fmt.Print("payment is successfull  ", i, backOffTime)
			return nil
		}

		fmt.Print("payment is unsuccessful  ", i, backOffTime)
		time.Sleep(backOffTime)
		backOffTime *= 2
	}
	fmt.Print("maximum number of tries reached ")
	return errors.New("maximum number of tries reached  ")

}

var ErrPaymentFailed = errors.New("payment failed")

func (store *Store) CreateOrder(userID int,
	items []models.LineItem,
	status string) (*models.Order, error) {

	totalPrice := 0
	var lineItems []models.LineItem

	for _, item := range items {
		storeItem, exists := store.Items[item.ItemID]

		if !exists {
			return nil, errors.New("item not found")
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
		return nil, errors.New("cart is empty")
	}

	err := store.processPaymentWithRetry()
	if err != nil {
		return nil, ErrPaymentFailed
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
	delete(store.Carts, userID)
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
func (store *Store) CreateUserCart(cart *models.Cart) {
	cart.LastActivity = time.Now()
	store.Carts[cart.UserID] = cart
}

func (store *Store) UpdateCartItemQuantity(userId int, itemId int, newQuantity int) (*models.Cart, error) {
	cart, exists := store.Carts[userId]
	if !exists {
		return nil, errors.New("cart not found")
	}
	for i, item := range cart.Items {
		if item.ItemID == itemId {
			cart.Items[i].Quantity = newQuantity
			return cart, nil
		}

	}
	return nil, errors.New("item not found in cart")

}
func (store *Store) DeleteCartItem(userID int, itemID int) error {
	cart, exists := store.Carts[userID]
	if !exists {
		return errors.New("cart not found")
	}
	if len(cart.Items) == 1 && cart.Items[0].ItemID == itemID {
		delete(store.Carts, userID)
		return nil
	}
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			return nil
		}
	}
	return errors.New("item not found in cart")
}
func (store *Store) GetIdempotencyRecord(key string) (*IdempotencyRecord, bool) {
	rec, exists := store.IdempotencyRecords[key]
	return rec, exists
}

func (store *Store) SaveIdempotencyRecord(key string, rec *IdempotencyRecord) {
	store.IdempotencyRecords[key] = rec
}
func (store *Store) GetUserCart(userID int) (*models.Cart, error) {
	cart, exists := store.Carts[userID]
	if !exists {
		return nil, errors.New("cart not found")
	}

	if time.Since(cart.LastActivity) > 30*time.Minute {
		delete(store.Carts, userID)
		return nil, errors.New("cart not found")
	}
	cart.LastActivity = time.Now()
	return cart, nil
}
