package store

import (
	"checkout-api/models"
	"errors"
	"fmt"
	"math/rand"
	"time"
)

type IdempotencyRecord struct {
	StatusCode   int
	ResponseBody []byte
	RequestBody  []byte
	CreatedAt    time.Time
}

type PaymentResult struct {
	Success  bool   `json:"success"`
	Attempts int    `json:"attempts"`
	Error    string `json:"error,omitempty"`
}

type Store struct {
	users       map[int]*models.User
	items       map[int]*models.Item
	orders      map[int]*models.Order
	carts       map[int]*models.Cart
	idempotency map[string]IdempotencyRecord

	nextOrderID int
	nextUserID  int
	nextItemID  int
}

func NewStore() *Store {
	s := &Store{
		users:       make(map[int]*models.User),
		items:       make(map[int]*models.Item),
		orders:      make(map[int]*models.Order),
		carts:       make(map[int]*models.Cart),
		idempotency: make(map[string]IdempotencyRecord),

		nextOrderID: 1,
		nextUserID:  1,
		nextItemID:  4,
	}

	s.items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "A fast laptop",
		Price:       120000,
		Stock:       100,
		Category:    "electronics",
	}
	s.items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Wireless mouse",
		Price:       2500,
		Stock:       100,
		Category:    "electronics",
	}
	s.items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Mechanical keyboard",
		Price:       8000,
		Stock:       100,
		Category:    "mechanics",
	}

	return s
}

// Item Methods
func (s *Store) GetItems() []*models.Item {
	items := make([]*models.Item, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items
}

func (s *Store) GetItem(id int) *models.Item {
	return s.items[id]
}

// User Methods
func (s *Store) CreateUser(name string, email string, password string) *models.User {
	user := &models.User{
		ID:       s.nextUserID,
		Name:     name,
		Email:    email,
		Password: password,
	}
	s.users[user.ID] = user
	s.nextUserID++
	return user
}

func (s *Store) GetUsers() []*models.User {
	users := make([]*models.User, 0, len(s.users))
	for _, user := range s.users {
		users = append(users, user)
	}
	return users
}

func (s *Store) GetUserByID(id int) *models.User {
	return s.users[id]
}

// Order Methods
func (s *Store) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	order := &models.Order{
		ID:     s.nextOrderID,
		UserID: userID,
		Items:  items,
		Total:  total,
		Status: status,
	}
	s.orders[order.ID] = order
	s.nextOrderID++
	return order
}

func (s *Store) GetOrders() []*models.Order {
	orders := make([]*models.Order, 0, len(s.orders))
	for _, order := range s.orders {
		orders = append(orders, order)
	}
	return orders
}

func (s *Store) GetOrdersByUserID(userID int) []*models.Order {
	orders := make([]*models.Order, 0, len(s.orders))
	for _, order := range s.orders {
		if order.UserID == userID {
			orders = append(orders, order)
		}
	}
	return orders
}

// Cart Methods
func (s *Store) CreateUserCart(cart *models.Cart) {
	cart.UpdatedAt = time.Now()
	s.carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	c, ok := s.carts[userID]
	if !ok {
		return nil
	}
	if c.UpdatedAt.IsZero() || time.Since(c.UpdatedAt) > 30*time.Minute {
		delete(s.carts, userID)
		return nil
	}
	return c
}

func (s *Store) SaveCart(cart *models.Cart) {
	cart.UpdatedAt = time.Now()
	s.carts[cart.UserID] = cart
}

func (s *Store) DeleteCart(userID int) {
	delete(s.carts, userID)
}

// Idempotency Methods
func (s *Store) GetIdempotency(key string) (*IdempotencyRecord, bool) {
	record, exists := s.idempotency[key]
	if !exists {
		return nil, false
	}
	if time.Since(record.CreatedAt) > 24*time.Hour {
		delete(s.idempotency, key)
		return nil, false
	}
	return &record, true
}

func (s *Store) SaveIdempotency(key string, statusCode int, body []byte, requestBody []byte) {
	s.idempotency[key] = IdempotencyRecord{
		StatusCode:   statusCode,
		ResponseBody: body,
		RequestBody:  requestBody,
		CreatedAt:    time.Now(),
	}
}

// Payment Retries
func MockPayment() error {
	if rand.Intn(2) == 1 {
		return errors.New("payment gateway timeout")
	}
	return nil
}

const maxRetries = 3

func (s *Store) ProcessPaymentWithRetries() PaymentResult {
	backoff := 100 * time.Millisecond

	for i := 0; i < maxRetries; i++ {
		attempts := i + 1
		err := MockPayment()
		if err == nil {
			fmt.Printf("Payment succeeded in %d attempt(s)\n", attempts)
			return PaymentResult{
				Success:  true,
				Attempts: attempts,
			}
		}

		fmt.Printf("Payment failed attempt %d. Waiting %v...\n", attempts, backoff)
		time.Sleep(backoff)
		backoff *= 2
	}

	return PaymentResult{
		Success:  false,
		Attempts: maxRetries,
		Error:    "payment gateway timeout after max retries",
	}
}
