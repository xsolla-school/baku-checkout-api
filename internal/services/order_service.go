package services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"checkout-api/internal/models"
	storage "checkout-api/internal/storage"
)

type OrderStore interface {
	GetItem(ctx context.Context, id int) (*models.Item, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error
}

type OrderService struct {
	store OrderStore
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

type CreateOrderFromCartResult struct {
	ResponseBody []byte
	StatusCode   int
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
		if errors.Is(err, storage.ErrCartNotFound) {
			return nil, PaymentResult{}, fmt.Errorf("get user cart: %w", ErrCartNotFound)
		}
		return nil, PaymentResult{}, fmt.Errorf("get user cart: %w", err)
	}
	if len(cart.Items) == 0 {
		return nil, PaymentResult{}, fmt.Errorf("create order from cart: %w", ErrCartEmpty)
	}

	total := 0
	for _, item := range cart.Items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			if errors.Is(err, storage.ErrItemNotFound) {
				return nil, PaymentResult{}, fmt.Errorf("get item: %w", ErrItemNotFound)
			}
			return nil, PaymentResult{}, fmt.Errorf("get item: %w", err)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("create order from cart: %w", fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID))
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
		if errors.Is(err, storage.ErrItemNotFound) {
			return nil, PaymentResult{}, fmt.Errorf("create order from cart: %w", ErrItemNotFound)
		}
		if errors.Is(err, storage.ErrInsufficientStock) {
			return nil, PaymentResult{}, fmt.Errorf("create order from cart: %w", ErrInsufficientStock)
		}
		return nil, PaymentResult{}, fmt.Errorf("create order from cart: %w", err)
	}

	if payment.Success {
		if err := s.store.DeleteUserCart(ctx, userID); err != nil {
			return nil, PaymentResult{}, fmt.Errorf("delete user cart: %w", err)
		}
	}

	return order, payment, nil
}

func (s *OrderService) CreateOrderFromCartWithIdempotency(ctx context.Context, userID int, idempotencyKey string) (*CreateOrderFromCartResult, error) {
	record, err := s.store.GetIdempotencyRecord(ctx, idempotencyKey)
	if err != nil {
		return nil, fmt.Errorf("get idempotency record: %w", err)
	}

	if record != nil && time.Now().Before(record.Expiry) {
		return &CreateOrderFromCartResult{
			ResponseBody: record.Response,
			StatusCode:   record.StatusCode,
		}, nil
	}

	order, paymentResult, err := s.CreateOrderFromCart(ctx, userID)
	if err != nil {
		return nil, err
	}

	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	responseBody, err := json.Marshal(responseData)
	if err != nil {
		return nil, fmt.Errorf("marshal order response: %w", err)
	}

	statusCode := http.StatusCreated
	if !paymentResult.Success {
		statusCode = http.StatusPaymentRequired
	}

	record = &models.IdempotencyRecord{
		Response:   responseBody,
		StatusCode: statusCode,
		Expiry:     time.Now().Add(24 * time.Hour),
	}

	if err := s.store.SaveIdempotencyRecord(ctx, idempotencyKey, record); err != nil {
		return nil, fmt.Errorf("save idempotency record: %w", err)
	}

	return &CreateOrderFromCartResult{
		ResponseBody: responseBody,
		StatusCode:   statusCode,
	}, nil
}

func (s *OrderService) CreateOrder(ctx context.Context, userID int, items []models.LineItem) (*models.Order, PaymentResult, error) {
	if len(items) == 0 {
		return nil, PaymentResult{}, fmt.Errorf("create order: %w", ErrNoItems)
	}

	orderItems := make([]models.LineItem, 0, len(items))
	total := 0

	for _, item := range items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			if errors.Is(err, storage.ErrItemNotFound) {
				return nil, PaymentResult{}, fmt.Errorf("get item: %w", ErrItemNotFound)
			}
			return nil, PaymentResult{}, fmt.Errorf("get item: %w", err)
		}
		if storeItem.Stock < item.Quantity {
			return nil, PaymentResult{}, fmt.Errorf("create order: %w", fmt.Errorf("%w: item_id=%d", ErrInsufficientStock, item.ItemID))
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
		if errors.Is(err, storage.ErrItemNotFound) {
			return nil, PaymentResult{}, fmt.Errorf("create order: %w", ErrItemNotFound)
		}
		if errors.Is(err, storage.ErrInsufficientStock) {
			return nil, PaymentResult{}, fmt.Errorf("create order: %w", ErrInsufficientStock)
		}
		return nil, PaymentResult{}, fmt.Errorf("create order: %w", err)
	}

	return order, payment, nil
}
