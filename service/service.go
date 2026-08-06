package service

import (
	"checkout-api/models"
	"checkout-api/payment"
	"context"
	"fmt"
	"time"
)

type Store interface {
	GetItems(ctx context.Context, category, sort string) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	GetCartItems(ctx context.Context, cartID int) ([]models.CartItem, error)
	DeleteCart(ctx context.Context, userID int) error
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error)
	CreateOrderTx(ctx context.Context, order *models.Order) error
	UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error)
	CancelOrder(ctx context.Context, orderId int) error
	UpdateStock(ctx context.Context, id int, stock int) error
	CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error)
	AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	byID, err := s.store.GetItemByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return byID, nil
}

func (s *Service) CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error) {

	cart, err := s.store.CreateCart(ctx, userID, cartItems)

	if err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}

	return cart, nil
}

func (s *Service) GetCartItems(ctx context.Context, cartID int) ([]models.CartItem, error) {

	cartItems, err := s.store.GetCartItems(ctx, cartID)

	if err != nil {
		return nil, fmt.Errorf("get cartItems: %w", err)
	}

	return cartItems, nil
}

func (s *Service) DeleteCart(ctx context.Context, userID int) error {

	err := s.store.DeleteCart(ctx, userID)

	if err != nil {
		return fmt.Errorf("delete user cart: %w", err)
	}

	return nil
}

func (s *Service) CreateOrder(ctx context.Context, userID int) (*models.Order, error) {

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	items, err := s.store.GetCartItems(ctx, cart.ID)
	if err != nil {
		return nil, fmt.Errorf("get cartItems: %w", err)
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("cart is empty")
	}

	var lineItems []models.LineItem
	total := 0

	for _, item := range items {
		if item.Quantity <= 0 {
			return nil, fmt.Errorf("quantity must be greater than 0")
		}

		itm, err := s.store.GetItemByID(ctx, item.ItemID)
		if err != nil {
			return nil, fmt.Errorf("get item by id: %w", err)
		}

		total += item.Quantity * itm.Price

		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    itm.Price,
		})
	}

	order := &models.Order{
		UserID:     userID,
		TotalPrice: total,
		Items:      lineItems,
		Status:     "pending",
		CreatedAt:  time.Now(),
	}

	err = s.store.CreateOrderTx(ctx, order)

	if err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	err = payment.WithRetry()
	if err != nil {

		return nil, fmt.Errorf("payment failed: %w", err)
	}

	order.Status = "paid"

	_ = s.store.DeleteCart(ctx, cart.ID)

	return order, nil
}

func (s *Service) GetOrderByID(ctx context.Context, id int) (*models.Order, error) {

	return s.store.GetOrderByID(ctx, id)
}

func (s *Service) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {

	cart, err := s.store.GetUserCart(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	return cart, nil
}

func (s *Service) GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error) {

	return s.store.GetUserOrders(ctx, userID)
}

func (s *Service) CancelOrder(ctx context.Context, orderId int) error {

	err := s.store.CancelOrder(ctx, orderId)

	if err != nil {
		return fmt.Errorf("cancel order: %w", err)
	}

	return nil
}

func (s *Service) UpdateStock(ctx context.Context, id int, stock int) error {

	if stock < 0 {
		return fmt.Errorf("stock must be greater than 0")
	}
	err := s.store.UpdateStock(ctx, id, stock)
	if err != nil {
		return fmt.Errorf("update stock: %w", err)

	}

	return nil
}

func (s *Service) CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error) {

	statusCode, body, err := s.store.CheckIdempotencyKey(ctx, userID, key)

	if err != nil {
		return 0, nil, fmt.Errorf("check idempotency key: %w", err)
	}

	return statusCode, body, nil
}

func (s *Service) AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error {

	return s.store.AddIdempotencyKey(ctx, userID, key, statusCode, body)
}

func (s *Service) GetItems(ctx context.Context, filter models.FilterRequest) ([]*models.Item, error) {

	return s.store.GetItems(ctx, filter.Category, filter.Sort)
}

func (s *Service) UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error) {
	if quantity < 0 {
		return nil, fmt.Errorf("quantity cannot be negative")
	}

	item, err := s.GetItemByID(ctx, itemID)
	if err != nil {
		return nil, fmt.Errorf("get item: %w", err)
	}

	if quantity > 0 && item.Stock < quantity {
		return nil, fmt.Errorf("item %d has insufficient stock (available: %d)", itemID, item.Stock)
	}

	_, err = s.GetUserCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	updatedItems, err := s.store.UpdateCartItems(ctx, userID, itemID, quantity)
	if err != nil {
		return nil, fmt.Errorf("update items: %w", err)
	}

	return updatedItems, nil
}
