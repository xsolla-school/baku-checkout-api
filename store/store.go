package store

import (
	"errors"
	"log"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"

	"checkout-api/dto"
	"checkout-api/models"
)

type Store struct {
	keyLocks sync.Map // map[string]*sync.Mutex

	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	Carts       map[int]*models.Cart
	Idempotency map[string]*models.IdempotencyRecord
	NextOrderId int
}

func NewStore() *Store {
	store := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		Carts:       make(map[int]*models.Cart),
		Idempotency: make(map[string]*models.IdempotencyRecord),

		NextOrderId: 1,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Category:    "Electronics",
		Price:       120000,
		StockSize:   100,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "Electronics",
		Price:       2500,
		StockSize:   100,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "Electronics",
		Price:       8000,
		StockSize:   100,
	}
	store.Items[4] = &models.Item{
		ID:          4,
		Name:        "Chair",
		Description: "Chair",
		Category:    "Furniture",
		Price:       8000,
		StockSize:   100,
	}
	store.Items[5] = &models.Item{
		ID:          5,
		Name:        "Table",
		Description: "Table",
		Category:    "Furniture",
		Price:       8000,
		StockSize:   100,
	}

	return store
}

func (store *Store) GetItems(category string, sortBy string) []*models.Item {
	items := make([]*models.Item, 0, len(store.Items))
	for _, item := range store.Items {
		//? EqualFold compares strings case-insensitively
		if category == "" || strings.EqualFold(item.Category, category) {
			items = append(items, item)
		}
	}

	// i < j -> ascending, j < i -> descending
	sort.Slice(items, func(i, j int) bool {
		switch strings.ToLower(sortBy) {
		case "price":
			return items[i].Price < items[j].Price
		case "name":
			return items[i].Name < items[j].Name
		case "stock":
			return items[i].StockSize < items[j].StockSize
		default:
			return true
		}
	})

	return items
}

func (store *Store) GetItem(id int) *models.Item {
	return store.Items[id]
}

// create order
func mockPayment() error {
	if rand.Intn(2) == 0 {
		return errors.New("payment failed")
	}
	return nil
}

func (store *Store) CreateOrder(req dto.CreateOrderRequest) (*models.Order, error) {
	for _, item := range req.Items {
		if store.GetItem(item.ItemID) == nil {
			return nil, errors.New("item not found")
		}
	}

	// implement delay and retries
	delay := 100 * time.Millisecond

	var err error
	for attempt := 1; attempt <= 3; attempt++ {
		err = mockPayment()
		if err == nil {
			break
		}

		log.Printf("Attempt %d failed, retrying after %v...", attempt, delay)
		time.Sleep(delay)
		delay *= 2
	}
	if err != nil {
		return nil, err
	}

	order := &models.Order{
		ID:         store.NextOrderId,
		UserID:     req.UserID,
		Items:      req.Items,
		TotalPrice: req.Total,
		Status:     req.Status,
	}
	store.Orders[store.NextOrderId] = order
	store.NextOrderId++ // increment dummy ID

	return order, err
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
	cart.AccessedAt = time.Now()
	store.Carts[cart.UserID] = cart
}

func (store *Store) GetUserCart(userID int) *models.Cart {
	cart := store.Carts[userID]
	if cart == nil {
		return nil
	}
	if time.Since(cart.AccessedAt) > 30*time.Minute {
		store.DeleteUserCart(userID)
		return nil
	}
	cart.AccessedAt = time.Now() // reset time if accessed
	return cart
}

func (store *Store) DeleteUserCart(userID int) {
	delete(store.Carts, userID) // deletion for maps
}

// idempotency handling
func (store *Store) GetIdempotencyResponse(key string) *models.IdempotencyRecord {
	record, ok := store.Idempotency[key]
	if !ok || time.Now().After(record.ExpiresAt) {
		return nil
	}
	return record
}

func (store *Store) SetIdempotencyResponse(key string, statusCode int, data map[string]string, requestBody []byte) {
	store.Idempotency[key] = &models.IdempotencyRecord{
		StatusCode:  statusCode,
		Data:        data,
		RequestBody: requestBody,
		ExpiresAt:   time.Now().Add(24 * time.Hour),
	}
}

func (store *Store) LockIdempotencyKey(key string) {
	v, _ := store.keyLocks.LoadOrStore(key, &sync.Mutex{})
	v.(*sync.Mutex).Lock() // should be casted to sync.Mutex because it returns any
}

func (store *Store) UnlockIdempotencyKey(key string) {
	v, ok := store.keyLocks.Load(key)
	if ok {
		v.(*sync.Mutex).Unlock()
	}
}
