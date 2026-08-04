package memory

import (
	"checkout-api/internal/model"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrCartEmpty       = errors.New("cart is empty")
	ErrInsufficientQty = errors.New("insufficient stock")
	ErrInvalidQty      = errors.New("quantity must be greater than zero")
)

const CartTTL = 30 * time.Minute

type ItemPatch struct {
	Name     *string
	Category *string
	Price    *float64
	Stock    *int
}

type Store struct {
	mu sync.Mutex
	items   map[string]*model.Item
	itemSeq int
	
	carts map[int]*model.Cart
	
	orders     map[string]*model.Order
	orderSeq   int
	userOrders map[int][]string
	
	idempotency map[string]*model.Order
}

func New() *Store {
	return &Store{
		items:       make(map[string]*model.Item),
		carts:       make(map[int]*model.Cart),
		orders:      make(map[string]*model.Order),
		userOrders:  make(map[int][]string),
		idempotency: make(map[string]*model.Order),
	}
}

func (s *Store) CreateItem(name, category string, price float64, stock int) *model.Item { //error
	
	s.itemSeq++
	now := time.Now().UTC()
	item := &model.Item{
		ID:        fmt.Sprintf("item-%d", s.itemSeq),
		Name:      name,
		Category:  category,
		Price:     price,
		Stock:     stock,
		CreatedAt: now,
		UpdatedAt: now,
	}
	s.items[item.ID] = item
	
	cp := *item
	return &cp
}

func (s *Store) GetItem(id string) (*model.Item, error) {
	item, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *item
	return &cp, nil
}

func (s *Store) ReplaceItem(id string, name, category string, price float64, stock int) (*model.Item, error) {
	existing, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	
	existing.Name = name
	existing.Category = category
	existing.Price = price
	existing.Stock = stock
	existing.UpdatedAt = time.Now().UTC()
	
	cp := *existing
	return &cp, nil
}

func (s *Store) PatchItem(id string, patch ItemPatch) (*model.Item, error) {
	
	existing, ok := s.items[id]
	if !ok {
		return nil, ErrNotFound
	}
	
	if patch.Name != nil {
		existing.Name = *patch.Name
	}
	if patch.Category != nil {
		existing.Category = *patch.Category
	}
	if patch.Price != nil {
		existing.Price = *patch.Price
	}
	if patch.Stock != nil {
		existing.Stock = *patch.Stock
	}
	existing.UpdatedAt = time.Now().UTC()
	
	cp := *existing
	return &cp, nil
}

func (s *Store) DeleteItem(id string) error {
	if _, ok := s.items[id]; !ok {
		return ErrNotFound
	}
	delete(s.items, id)
	return nil
}

func (s *Store) ListItems(category, sortBy string) []*model.Item {
	out := make([]*model.Item, 0, len(s.items))
	for _, item := range s.items {
		if category != "" && !strings.EqualFold(item.Category, category) {
			continue
		}
		cp := *item
		out = append(out, &cp)
	}
	
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	
	switch sortBy {
	case "price":
		sort.SliceStable(out, func(i, j int) bool { return out[i].Price < out[j].Price })
	case "-price":
		sort.SliceStable(out, func(i, j int) bool { return out[i].Price > out[j].Price })
	}
	
	return out
}

func (s *Store) cartFor(userID int) *model.Cart {
	cart, ok := s.carts[userID]
	if ok && CartTTL > 0 && time.Since(cart.UpdatedAt) > CartTTL {
		delete(s.carts, userID)
		ok = false
	}
	if !ok {
		cart = &model.Cart{
			ID:        fmt.Sprintf("cart-%d", userID),
			UserID:    userID,
			Items:     []model.LineItem{},
			UpdatedAt: time.Now().UTC(),
		}
		s.carts[userID] = cart
	}
	return cart
}

func (s *Store) GetCart(userID int) *model.Cart {
	
	cart := s.cartFor(userID)
	cp := *cart
	cp.Items = append([]model.LineItem(nil), cart.Items...)
	return &cp
}

func (s *Store) AddCartItem(userID int, itemID string, quantity int) (*model.Cart, error) {
	if quantity <= 0 {
		return nil, ErrInvalidQty
	}
	
	item, ok := s.items[itemID]
	if !ok {
		return nil, ErrNotFound
	}
	
	userCart := s.cartFor(userID)
	
	currentQuantity := 0
	itemIndex := -1
	for i, lineItem := range userCart.Items {
		if lineItem.ItemID == itemID {
			itemIndex = i
			currentQuantity = lineItem.Quantity
			break
		}
	}
	
	if currentQuantity+quantity > item.Stock {
		
		return nil, ErrInsufficientQty
	}
	
	if itemIndex >= 0 {
		userCart.Items[itemIndex].Quantity += quantity
	} else {
		userCart.Items = append(userCart.Items, model.LineItem{ItemID: itemID, Quantity: quantity})
	}
	userCart.UpdatedAt = time.Now().UTC()
	
	cp := *userCart
	cp.Items = append([]model.LineItem(nil), userCart.Items...)
	return &cp, nil
}

func (s *Store) UpdateCartItemQty(userID int, itemID string, quantity int) (*model.Cart, error) {
	
	cart := s.cartFor(userID)
	
	idx := -1
	for i, li := range cart.Items {
		if li.ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, ErrNotFound
	}
	
	if quantity <= 0 {
		cart.Items = append(cart.Items[:idx], cart.Items[idx+1:]...)
	} else {
		if item, ok := s.items[itemID]; ok && quantity > item.Stock {
			return nil, ErrInsufficientQty
		}
		cart.Items[idx].Quantity = quantity
	}
	cart.UpdatedAt = time.Now().UTC()
	
	cp := *cart
	cp.Items = append([]model.LineItem(nil), cart.Items...)
	return &cp, nil
}

func (s *Store) RemoveCartItem(userID int, itemID string) (*model.Cart, error) {
	
	cart := s.cartFor(userID)
	idx := -1
	for i, li := range cart.Items {
		if li.ItemID == itemID {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, ErrNotFound
	}
	cart.Items = append(cart.Items[:idx], cart.Items[idx+1:]...)
	cart.UpdatedAt = time.Now().UTC()
	
	cp := *cart
	cp.Items = append([]model.LineItem(nil), cart.Items...)
	return &cp, nil
}

func (s *Store) ClearCart(userID int) {
	delete(s.carts, userID)
}

func (s *Store) FindIdempotentOrder(key string) (*model.Order, bool) {
	if key == "" {
		return nil, false
	}
	order, ok := s.idempotency[key]
	return order, ok
}

func (s *Store) CheckoutCart(userID int, idempotencyKey string, pay func(float64) error) (*model.Order, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	if idempotencyKey != "" {
		if order, ok := s.idempotency[idempotencyKey]; ok {
			return order, nil
		}
	}
	
	cart, ok := s.carts[userID]
	if !ok || len(cart.Items) == 0 {
		return nil, ErrCartEmpty
	}
	
	if CartTTL > 0 && time.Since(cart.UpdatedAt) > CartTTL {
		delete(s.carts, userID)
		return nil, ErrCartEmpty
	}
	
	orderItems := make([]model.OrderItem, 0, len(cart.Items))
	var total float64
	
	for _, li := range cart.Items {
		item, ok := s.items[li.ItemID]
		if !ok {
			return nil, fmt.Errorf("%w: item %s", ErrNotFound, li.ItemID)
		}
		
		if item.Stock < li.Quantity {
			return nil, fmt.Errorf("%w: item %s", ErrInsufficientQty, li.ItemID)
		}
		
		subtotal := item.Price * float64(li.Quantity)
		total += subtotal
		
		orderItems = append(orderItems, model.OrderItem{
			ItemID:    item.ID,
			Name:      item.Name,
			Quantity:  li.Quantity,
			UnitPrice: item.Price,
			Subtotal:  subtotal,
		})
	}
	
	if pay != nil {
		if err := pay(total); err != nil {
			return nil, err
		}
	}
	
	for _, li := range cart.Items {
		item := s.items[li.ItemID]
		item.Stock -= li.Quantity
		item.UpdatedAt = time.Now().UTC()
	}
	
	s.orderSeq++
	
	order := &model.Order{
		ID:        fmt.Sprintf("order-%d", s.orderSeq),
		UserID:    userID,
		Items:     orderItems,
		Total:     total,
		Status:    model.OrderStatusPaid,
		CreatedAt: time.Now().UTC(),
	}
	
	s.orders[order.ID] = order
	s.userOrders[userID] = append(s.userOrders[userID], order.ID)
	
	delete(s.carts, userID)
	
	if idempotencyKey != "" {
		s.idempotency[idempotencyKey] = order
	}
	
	return order, nil
}

func (s *Store) GetOrder(id string) (*model.Order, error) {
	order, ok := s.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	cp := *order
	return &cp, nil
}

func (s *Store) GetUserOrders(userID int) []*model.Order {
	ids := s.userOrders[userID]
	out := make([]*model.Order, 0, len(ids))
	for i := len(ids) - 1; i >= 0; i-- {
		if order, ok := s.orders[ids[i]]; ok {
			cp := *order
			out = append(out, &cp)
		}
	}
	return out
}

func (s *Store) CancelOrder(id string) (*model.Order, error) {
	
	order, ok := s.orders[id]
	if !ok {
		return nil, ErrNotFound
	}
	if order.Status == model.OrderStatusCancelled {
		cp := *order
		return &cp, nil
	}
	
	for _, oi := range order.Items {
		if item, ok := s.items[oi.ItemID]; ok {
			item.Stock += oi.Quantity
			item.UpdatedAt = time.Now().UTC()
		}
	}
	order.Status = model.OrderStatusCancelled
	
	cp := *order
	return &cp, nil
}
