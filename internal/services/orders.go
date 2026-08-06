package services

import (
	"context"
	"errors"
	"fmt"
	"strings"
	
	"checkout-api/internal/models"
	"checkout-api/internal/storage/postgres"
)

type OrderStore interface {
	CheckoutOrder(ctx context.Context, userID int, idempotencyKey string, payFunc func(amount float64) error) (*models.Order, error)
	GetByID(ctx context.Context, id string) (*models.Order, error)
	ListByUserID(ctx context.Context, userID int) ([]*models.Order, error)
	Cancel(ctx context.Context, id string) (*models.Order, error)
}
type PaymentHandler func(amount float64) error

type OrderService struct {
	repo OrderStore
}

func NewOrderService(repo OrderStore) *OrderService {
	return &OrderService{repo: repo}
}

type CheckoutInput struct {
	UserID         int
	IdempotencyKey string
	Payment        PaymentHandler
}

func (s *OrderService) CheckoutOrder(ctx context.Context, input CheckoutInput) (*models.Order, error) {
	if input.UserID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	
	order, err := s.repo.CheckoutOrder(
		ctx,
		input.UserID,
		strings.TrimSpace(input.IdempotencyKey),
		input.Payment,
	)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrCartEmpty):
			return nil, fmt.Errorf("%w", ErrCartEmpty)
		
		case errors.Is(err, postgres.ErrInsufficientStock):
			return nil, fmt.Errorf("%w", ErrInsufficientStock)
		
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		default:
			return nil, fmt.Errorf("checkout failed: %w", err)
		}
	}
	
	return order, nil
}

func (s *OrderService) GetOrderByID(ctx context.Context, id string) (*models.Order, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: invalid order id", ErrInvalidInput)
	}
	
	order, err := s.repo.GetByID(ctx, strings.TrimSpace(id))
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrOrderNotFound):
			return nil, fmt.Errorf("%w", ErrOrderNotFound)
		
		default:
			return nil, fmt.Errorf("failed to get order: %w", err)
		}
	}
	
	return order, nil
}
func (s *OrderService) GetOrderHistoryByUserID(ctx context.Context, userID int) ([]*models.Order, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	
	orders, err := s.repo.ListByUserID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrOrderNotFound):
			return nil, fmt.Errorf("%w", ErrOrderNotFound)
		
		default:
			return nil, fmt.Errorf("failed to list user orders: %w", err)
		}
	}
	
	return orders, nil
}

func (s *OrderService) CancelOrder(ctx context.Context, id string) (*models.Order, error) {
	if strings.TrimSpace(id) == "" {
		return nil, fmt.Errorf("%w: invalid order id", ErrInvalidInput)
	}
	return s.repo.Cancel(ctx, id)
}