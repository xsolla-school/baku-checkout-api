package store

import (
	"checkout-api/models"
	"checkout-api/payment"
	"fmt"
	"sort"
	"sync"
	"time"
)

type Store struct {
	mu              sync.Mutex
	Users           map[int]*models.User
	Items           map[int]*models.Item
	Carts           map[int]*models.Cart
	Orders          map[int]*models.Order
	IdempotencyKeys map[string]*models.Order

	NextOrderId int
	NextUserId  int
	NextItemId  int
}

func NewStore() *Store {
	store := &Store{
		Items:           make(map[int]*models.Item),
		Orders:          make(map[int]*models.Order),
		Users:           make(map[int]*models.User),
		Carts:           make(map[int]*models.Cart),
		IdempotencyKeys: make(map[string]*models.Order),
		NextItemId:      4,
		NextUserId:      3,
		NextOrderId:     3,
	}

	store.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Category:    "electronics",
		Description: "Laptop",
		Price:       120000,
		Stock:       10,
	}
	store.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Category:    "electronics",
		Description: "Mouse",
		Price:       2500,
		Stock:       10,
	}
	store.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Category:    "electronics",
		Description: "Keyboard",
		Price:       8000,
		Stock:       10,
	}

	store.Users[1] = &models.User{
		ID:        1,
		FirstName: "John",
		LastName:  "Smith",
	}

	store.Users[2] = &models.User{
		ID:        2,
		FirstName: "Jane",
		LastName:  "Smith",
	}

	store.Orders[1] = &models.Order{
		ID:     1,
		UserID: 1,
		Items: []models.LineItem{
			{
				ItemID:   1,
				Quantity: 1,
				Price:    120000,
			},
			{
				ItemID:   2,
				Quantity: 2,
				Price:    2500,
			},
		},
		TotalPrice: 125000,
		Status:     "paid",
	}

	store.Orders[2] = &models.Order{
		ID:     2,
		UserID: 1,
		Items: []models.LineItem{
			{
				ItemID:   3,
				Quantity: 3,
				Price:    8000,
			},
		},
		TotalPrice: 24000,
		Status:     "pending",
	}

	return store
}

func (s *Store) GetItems(filterRequest models.FilterRequest) []*models.Item {
	items := make([]*models.Item, 0, len(s.Items))

	for _, item := range s.Items {

		if filterRequest.Category != "" && item.Category != filterRequest.Category {

			continue
		}

		items = append(items, item)
	}

	if filterRequest.Sort == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	return items
}
func (s *Store) GetItemByID(id int) *models.Item {
	return s.Items[id]
}

func (s *Store) CreateOrder(userID int) (*models.Order, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	userCart := s.GetUserCart(userID)
	if userCart == nil || len(userCart.CartItems) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	total := 0
	lineItems := make([]models.LineItem, 0, len(userCart.CartItems))

	for _, item := range userCart.CartItems {
		itm := s.GetItemByID(item.ItemID)

		if itm == nil {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}

		if itm.Stock < item.Quantity {
			return nil, fmt.Errorf("item %d is too low", item.ItemID)
		}

		total += itm.Price * item.Quantity

		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    itm.Price,
		})

	}

	if err := payment.WithRetry(); err != nil {
		return nil, fmt.Errorf("could not process order: %w", err)
	}

	for _, item := range userCart.CartItems {
		itm := s.GetItemByID(item.ItemID)

		err := s.updateStockInternal(itm.ID, itm.Stock-item.Quantity)

		if err != nil {
			return nil, err
		}
	}

	order := &models.Order{
		ID:         s.NextOrderId,
		UserID:     userID,
		Items:      lineItems,
		TotalPrice: total,
		Status:     "paid",
	}

	s.Orders[order.ID] = order
	s.NextOrderId++
	s.deleteCartInternal(userID)

	return order, nil
}

func (s *Store) GetOrderByID(id int) *models.Order {
	return s.Orders[id]
}

func (s *Store) GetUserOrders(id int) []*models.Order {

	orders := make([]*models.Order, 0, len(s.Orders))
	for _, order := range s.Orders {

		if order.UserID == id {
			orders = append(orders, order)
		}
	}

	return orders
}

func (s *Store) CancelOrder(orderId int) error {

	s.mu.Lock()
	defer s.mu.Unlock()

	order := s.GetOrderByID(orderId)

	if order == nil {
		return fmt.Errorf("order not found")
	}

	if err := payment.Refund(); err != nil {
		return fmt.Errorf("could not process Refund: %w", err)
	}

	for _, lineItem := range order.Items {
		existItem := s.GetItemByID(lineItem.ItemID)

		if existItem == nil {
			return fmt.Errorf("item %d not found", lineItem.ItemID)
		}

		err := s.updateStockInternal(lineItem.ItemID, lineItem.Quantity+existItem.Stock)
		if err != nil {
			return err
		}
	}

	delete(s.Orders, orderId)

	return nil

}

func (s *Store) UpdateStock(id int, stock int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.updateStockInternal(id, stock)
}

func (s *Store) updateStockInternal(itemID int, stock int) error {

	item := s.GetItemByID(itemID)

	if item == nil {

		return fmt.Errorf("item %d not found", itemID)
	}
	item.Stock = stock

	return nil
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	return s.Carts[userID]
}

func (s *Store) CreateCart(userID int, cartItems []models.CartItem) (*models.Cart, error) {

	s.mu.Lock()
	defer s.mu.Unlock()

	if s.GetUserCart(userID) != nil {
		return nil, fmt.Errorf("user cart %d already exists", userID)
	}

	for _, item := range cartItems {

		itm := s.GetItemByID(item.ItemID)
		if itm == nil {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}
		if itm.Stock < item.Quantity {
			return nil, fmt.Errorf("item %d is too low", item.ItemID)
		}
	}

	cart := &models.Cart{
		UserID:         userID,
		CartItems:      cartItems,
		LastActivityAt: time.Now(),
	}

	s.Carts[userID] = cart

	return cart, nil
}

func (s *Store) UpdateCartItems(userID int, itemID int, quantity int) (*models.Cart, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if quantity <= 0 {
		return nil, fmt.Errorf("quantity must be greater than 0")
	}

	itm := s.GetItemByID(itemID)
	if itm == nil {
		return nil, fmt.Errorf("item %d not found", itemID)
	}
	if itm.Stock < quantity {
		return nil, fmt.Errorf("item %d stock is too low", itemID)
	}

	cart := s.GetUserCart(userID)
	if cart == nil {
		return nil, fmt.Errorf("user cart %d not found", userID)
	}

	found := false
	for i := range cart.CartItems {
		if cart.CartItems[i].ItemID == itemID {
			cart.CartItems[i].Quantity = quantity
			found = true
			break
		}
	}

	if !found {
		return nil, fmt.Errorf("item %d not found in cart", itemID)
	}

	cart.LastActivityAt = time.Now()

	return cart, nil
}

func (s *Store) DeleteCart(userID int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.deleteCartInternal(userID)
}

func (s *Store) deleteCartInternal(userID int) {
	delete(s.Carts, userID)
}

func (s *Store) CheckIdempotencyKey(key string) *models.Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.IdempotencyKeys[key]
}

func (s *Store) AddIdempotencyKey(key string, value *models.Order) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.IdempotencyKeys[key] = value

}

const cartTTL = 30 * time.Minute

func (s *Store) StartCartCleanupJob() {
	go func() {
		fmt.Sprintln("Starting cart cleanup job...")
		ticker := time.NewTicker(5 * time.Minute)
		for range ticker.C {
			fmt.Sprintln("Running cart cleanup job...")
			s.cleanupExpiredCarts()
		}
	}()
}

func (s *Store) cleanupExpiredCarts() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for userID, cart := range s.Carts {
		if time.Since(cart.LastActivityAt) > cartTTL {
			delete(s.Carts, userID)
		}
	}
}
