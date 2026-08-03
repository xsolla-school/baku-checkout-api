package service

import (
	"checkout-api/models"
	"checkout-api/store"
	"fmt"
	"time"
)

// PaymentResult represents a response from the payment provider.
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

// OrderService handles the business logic for orders.
type OrderService struct {
	store *store.Store
}

// NewOrderService creates a new service instance.
func NewOrderService(s *store.Store) *OrderService {
	return &OrderService{store: s}
}

func (s *OrderService) ProcessOrder(userID int, requestItems []models.LineItem) (*models.Order, PaymentResult, error) {
	total := 0
	var orderItems []models.LineItem

	for _, item := range requestItems {
		storeItem := s.store.GetItem(item.ItemID)
		if storeItem == nil {
			return nil, PaymentResult{}, fmt.Errorf("item %d not found", item.ItemID)
		}
		total += storeItem.Price * item.Quantity
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	paymentResult := processPaymentWithRetry(total)
	status := "paid"

	if !paymentResult.Success {
		status = "failed"
	} else {
		s.store.DeleteCart(userID)
	}

	order := s.store.CreateOrder(userID, orderItems, total, status)

	return order, paymentResult, nil
}

// mockProcessPayment simulates a payment provider call.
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

// processPaymentWithRetry wraps the mock payment in an exponential backoff loop
func processPaymentWithRetry(amount int) PaymentResult {
	maxRetries := 3
	backoff := 100 * time.Millisecond

	for attempt := 1; attempt <= maxRetries; attempt++ {
		result := mockProcessPayment(amount)

		if result.Success {
			return result
		}

		if attempt < maxRetries {
			time.Sleep(backoff)
			backoff *= 2
		}
	}

	return PaymentResult{
		Success: false,
		Error:   "Payment processing failed after 3 attempts",
	}
}
