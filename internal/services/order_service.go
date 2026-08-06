package services

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

// PaymentResult represents a response from the payment provider.
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

// OrderStore defines the interface for order storage operations
type OrderStore interface {
	GetItem(ctx context.Context, id int) *models.Item
	GetItemsByIDs(ctx context.Context, ids []int) ([]*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order
	DeleteCart(ctx context.Context, userID int)
}

// OrderService handles the business logic for orders.
type OrderService struct {
	store OrderStore
}

// NewOrderService creates a new service instance.
func NewOrderService(s OrderStore) *OrderService {
	return &OrderService{store: s}
}

func (s *OrderService) ProcessOrder(ctx context.Context, userID int, requestItems []models.LineItem) (*models.Order, PaymentResult, error) {
	// extract all requested Item IDs
	var itemIDs []int
	for _, item := range requestItems {
		itemIDs = append(itemIDs, item.ItemID)
	}

	// fetch all items from the database in one query
	storeItems, err := s.store.GetItemsByIDs(ctx, itemIDs)
	if err != nil {
		return nil, PaymentResult{}, fmt.Errorf("failed to fetch items: %w", err)
	}

	// build a map for instant O(1) lookups
	itemMap := make(map[int]*models.Item)
	for _, item := range storeItems {
		itemMap[item.ID] = item
	}

	total := 0
	var orderItems []models.LineItem
	for _, item := range requestItems {
		storeItem, exists := itemMap[item.ItemID]
		if !exists {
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
		s.store.DeleteCart(ctx, userID)
	}

	order := s.store.CreateOrder(ctx, userID, orderItems, total, status)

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
