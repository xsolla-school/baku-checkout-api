package services

import (
	models2 "checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

type OrderStore interface {
	CreateOrder(ctx context.Context, userID int, items []models2.LineItem, total int, status string) (*models2.Order, error)
	GetItemByID(ctx context.Context, id int) (*models2.Item, error)
	GetOrderByID(ctx context.Context, id int) (*models2.Order, error)
	GetOrdersByUserID(ctx context.Context, userID int) ([]*models2.Order, error)
	UpdateOrderStatus(ctx context.Context, id int, status string) error
	DecrementStock(ctx context.Context, itemID int, quantity int) error
	DeleteUserCart(ctx context.Context, userID int) error
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

type OrderService struct {
	store OrderStore
}

func NewOrderService(s OrderStore) *OrderService {
	return &OrderService{store: s}
}

func (s *OrderService) GetOrderByID(ctx context.Context, id int) (*models2.Order, error) {
	return s.store.GetOrderByID(ctx, id)
}

func (s *OrderService) GetOrdersByUserID(ctx context.Context, userID int) ([]*models2.Order, error) {
	return s.store.GetOrdersByUserID(ctx, userID)
}

func (s *OrderService) UpdateOrderStatus(ctx context.Context, id int, status string) error {
	return s.store.UpdateOrderStatus(ctx, id, status)
}

func (s *OrderService) CreateOrder(ctx context.Context, userID int, items []struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}) (*models2.Order, PaymentResult, error) {
	total := 0
	lineItems := make([]models2.LineItem, 0, len(items))
	for _, item := range items {
		storeItem, err := s.store.GetItemByID(ctx, item.ItemID)
		if err != nil || storeItem == nil {
			return nil, PaymentResult{}, fmt.Errorf("item %d not found: %w", item.ItemID, err)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("insufficient stock for item %d", item.ItemID)
		}
		total += storeItem.Price * item.Quantity
		lineItems = append(lineItems, models2.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	paymentResult := s.MockProcessPayment(total)
	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, err := s.store.CreateOrder(ctx, userID, lineItems, total, status)
	if err != nil {
		return nil, paymentResult, err
	}

	if paymentResult.Success {
		for _, item := range lineItems {
			if err := s.store.DecrementStock(ctx, item.ItemID, item.Quantity); err != nil {
				// LOG: In a real system, we should handle this serious inconsistency (paid but failed to decrement stock)
				fmt.Printf("CRITICAL: Failed to decrement stock for item %d after payment: %v\n", item.ItemID, err)
			}
		}
	}

	return order, paymentResult, nil
}

func (s *OrderService) CreateOrderFromCart(ctx context.Context, userID int, cart *models2.Cart) (*models2.Order, PaymentResult, error) {
	if cart == nil || len(cart.Items) == 0 {
		return nil, PaymentResult{}, fmt.Errorf("cart is empty")
	}

	total := 0
	for _, item := range cart.Items {
		storeItem, err := s.store.GetItemByID(ctx, item.ItemID)
		if err != nil || storeItem == nil {
			return nil, PaymentResult{}, fmt.Errorf("item %d from cart not found: %w", item.ItemID, err)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("insufficient stock for item %d in cart", item.ItemID)
		}
		total += item.Price * item.Quantity
	}

	paymentResult := s.MockProcessPayment(total)
	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, err := s.store.CreateOrder(ctx, userID, cart.Items, total, status)
	if err != nil {
		return nil, paymentResult, err
	}

	if paymentResult.Success {
		for _, item := range cart.Items {
			if err := s.store.DecrementStock(ctx, item.ItemID, item.Quantity); err != nil {
				fmt.Printf("CRITICAL: Failed to decrement stock for item %d after payment: %v\n", item.ItemID, err)
			}
		}
		if err := s.store.DeleteUserCart(ctx, userID); err != nil {
			fmt.Printf("ERROR: Failed to clear cart for user %d after order: %v\n", userID, err)
		}
	}

	return order, paymentResult, nil
}

func (s *OrderService) MockProcessPayment(amount int) PaymentResult {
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
