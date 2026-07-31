package store

import (
	"cmp"
	"errors"
	"slices"
	"strings"
	"time"

	"checkout-api/models"
)

const (
	idempotencyTTL = 24 * time.Hour
	cartTTL        = 30 * time.Minute
)

type idempotencyKey struct {
	userID int
	key    string
}

type idempotencyRecord struct {
	order     *models.Order
	createdAt time.Time
}

type Store struct {
	Items       map[int]*models.Item
	Orders      map[int]*models.Order
	NextOrderID int
	carts       map[int]*models.Cart
	idempotency map[idempotencyKey]idempotencyRecord
}

func NewStore() *Store {
	s := &Store{
		Items:       make(map[int]*models.Item),
		Orders:      make(map[int]*models.Order),
		NextOrderID: 1,
		carts:       make(map[int]*models.Cart),
		idempotency: make(map[idempotencyKey]idempotencyRecord),
	}

	s.Items[1] = &models.Item{
		ID:          1,
		Name:        "Laptop",
		Description: "Laptop",
		Category:    "electronics",
		Price:       120000,
		StockSize:   100,
	}
	s.Items[2] = &models.Item{
		ID:          2,
		Name:        "Mouse",
		Description: "Mouse",
		Category:    "accessories",
		Price:       2500,
		StockSize:   100,
	}
	s.Items[3] = &models.Item{
		ID:          3,
		Name:        "Keyboard",
		Description: "Keyboard",
		Category:    "accessories",
		Price:       8000,
		StockSize:   100,
	}

	return s
}

func (s *Store) GetItems(filter models.ItemFilter) []*models.Item {
	items := make([]*models.Item, 0, len(s.Items))
	for _, item := range s.Items {
		if filter.Category == "" || strings.EqualFold(item.Category, filter.Category) {
			items = append(items, item)
		}
	}

	switch filter.SortBy {
	case "name":
		slices.SortFunc(items, func(a, b *models.Item) int {
			return strings.Compare(a.Name, b.Name)
		})
	case "price":
		slices.SortFunc(items, func(a, b *models.Item) int {
			return cmp.Compare(a.Price, b.Price)
		})
	default:
		slices.SortFunc(items, func(a, b *models.Item) int {
			return cmp.Compare(a.ID, b.ID)
		})
	}

	return items
}

func (s *Store) GetItemByID(id int) *models.Item {
	return s.Items[id]
}

func (s *Store) CreateOrder(
	userID int,
	lineItems []models.LineItem,
	totalPrice int,
	status string) *models.Order {

	order := &models.Order{
		ID:         s.NextOrderID,
		UserID:     userID,
		Items:      lineItems,
		TotalPrice: totalPrice,
		Status:     status,
	}

	s.Orders[s.NextOrderID] = order
	s.NextOrderID++

	return order
}

func (s *Store) GetOrderHistory(userID int) []*models.Order {
	orders := make([]*models.Order, 0, len(s.Orders))
	for _, order := range s.Orders {
		if userID == order.UserID {
			orders = append(orders, order)
		}
	}
	return orders
}

func (s *Store) activeCart(userID int) (*models.Cart, bool) {
	cart, ok := s.carts[userID]
	if !ok {
		return nil, false
	}

	if time.Since(cart.LastActivity) > cartTTL {
		delete(s.carts, userID)
		return nil, false
	}

	return cart, true
}

func (s *Store) CreateUserCart(cart *models.Cart) {
	cart.LastActivity = time.Now()
	s.carts[cart.UserID] = cart
}

func (s *Store) GetUserCart(userID int) *models.Cart {
	cart, ok := s.activeCart(userID)
	if !ok {
		return nil
	}

	cart.LastActivity = time.Now()

	return cart
}

func (s *Store) UpdateCartItem(userID, itemID, quantity int) (*models.Cart, error) {
	cart, ok := s.activeCart(userID)
	if !ok {
		return nil, errors.New("cart not found")
	}

	cart.LastActivity = time.Now()

	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = quantity
			return cart, nil
		}
	}

	return nil, errors.New("item not in cart")
}

func (s *Store) DeleteCartItem(userID, itemID int) error {
	cart, ok := s.activeCart(userID)
	if !ok {
		return errors.New("cart not found")
	}

	cart.LastActivity = time.Now()

	lineItems := make([]models.LineItem, 0, len(cart.Items))

	for i := range cart.Items {
		if cart.Items[i].ItemID != itemID {
			lineItems = append(lineItems, cart.Items[i])
		}
	}
	cart.Items = lineItems

	if len(lineItems) == 0 {
		delete(s.carts, userID)
	}
	return nil
}

func (s *Store) DeleteCart(userID int) {
	delete(s.carts, userID)
}

func (s *Store) GetIdempotentOrder(userID int, key string) (*models.Order, bool) {
	record, ok := s.idempotency[idempotencyKey{
		userID: userID,
		key:    key,
	}]

	if !ok {
		return nil, false
	}

	if time.Since(record.createdAt) > idempotencyTTL {
		return nil, false
	}

	return record.order, true
}

func (s *Store) SaveIdempotentOrder(userID int, key string, order *models.Order) {
	s.idempotency[idempotencyKey{
		userID: userID,
		key:    key,
	}] = idempotencyRecord{
		order:     order,
		createdAt: time.Now(),
	}
}
