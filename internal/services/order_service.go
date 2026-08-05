package services

import (
	"context"
	"fmt"
	"time"

	"checkout-api/internal/models"
)

type OrderStore interface {
	GetItem(ctx context.Context, id int) (*models.Item, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
}

type OrderService struct {
	store OrderStore
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

func NewOrderService(store OrderStore) *OrderService {
	return &OrderService{store: store}
}

func mockProcessPayment(amount int) PaymentResult {
	if amount > 0 && amount < 1000000 {
		return PaymentResult{
			Success:       true,
			TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
		}
	}

	return PaymentResult{
		Success: false,
		Error:   "Payment declined",
	}
}

func (s *OrderService) CreateOrderFromCart(ctx context.Context, userID int) (*models.Order, PaymentResult, error) {
	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, PaymentResult{}, err
	}
	if cart == nil {
		return nil, PaymentResult{}, ErrCartNotFound
	}
	if len(cart.Items) == 0 {
		return nil, PaymentResult{}, ErrCartEmpty
	}

	total := 0
	for _, item := range cart.Items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			return nil, PaymentResult{}, err
		}
		if storeItem == nil {
			return nil, PaymentResult{}, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID)
		}

		total += item.Price * item.Quantity
	}

	payment := mockProcessPayment(total)

	status := "paid"
	if !payment.Success {
		status = "failed"
	}

	order, err := s.store.CreateOrder(ctx, userID, cart.Items, total, status)
	if err != nil {
		return nil, PaymentResult{}, err
	}

	if payment.Success {
		if err := s.store.DeleteUserCart(ctx, userID); err != nil {
			return nil, PaymentResult{}, err
		}
	}

	return order, payment, nil
}

func (s *OrderService) CreateOrder(ctx context.Context, userID int, items []models.LineItem) (*models.Order, PaymentResult, error) {
	if len(items) == 0 {
		return nil, PaymentResult{}, ErrNoItems
	}

	orderItems := make([]models.LineItem, 0, len(items))
	total := 0

	for _, item := range items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			return nil, PaymentResult{}, err
		}
		if storeItem == nil {
			return nil, PaymentResult{}, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID)
		}

		lineItem := models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		}
		orderItems = append(orderItems, lineItem)
		total += lineItem.Price * lineItem.Quantity
	}

	payment := mockProcessPayment(total)

	status := "paid"
	if !payment.Success {
		status = "failed"
	}

	order, err := s.store.CreateOrder(ctx, userID, orderItems, total, status)
	if err != nil {
		return nil, PaymentResult{}, err
	}

	return order, payment, nil
}
