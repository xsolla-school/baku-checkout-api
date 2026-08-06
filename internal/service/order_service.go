package service

import (
	"checkout-api/internal/models"
	"checkout-api/internal/payment"
	"context"
	"fmt"
	"time"
)

type OrderStore interface {
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error)
	CreateOrderTx(ctx context.Context, order *models.Order) error
	CancelOrder(ctx context.Context, orderId int) error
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
