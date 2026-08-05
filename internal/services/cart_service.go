package services

import (
	"context"
	"fmt"
	"time"

	"checkout-api/internal/models"
)

type CartStore interface {
	GetItem(ctx context.Context, id int) (*models.Item, error)
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
}

type CartService struct {
	store CartStore
}

func NewCartService(store CartStore) *CartService {
	return &CartService{store: store}
}

func (s *CartService) CreateCart(ctx context.Context, userID int, items []models.LineItem) (*models.Cart, error) {
	existingCart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if existingCart != nil {
		return nil, ErrCartAlreadyExists
	}
	if len(items) == 0 {
		return nil, ErrNoItems
	}

	orderItems := make([]models.LineItem, 0, len(items))
	for _, item := range items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			return nil, err
		}
		if storeItem == nil {
			return nil, fmt.Errorf("%w: %d", ErrItemNotFound, item.ItemID)
		}

		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	cart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: userID,
		Items:  orderItems,
	}

	if err := s.store.CreateUserCart(ctx, cart); err != nil {
		return nil, err
	}

	return cart, nil
}

func (s *CartService) GetCart(ctx context.Context, userID int) (*models.Cart, error) {
	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		return nil, ErrCartNotFound
	}

	return cart, nil
}

func (s *CartService) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	updated, err := s.store.UpdateCartItem(ctx, userID, itemID, quantity)
	if err != nil {
		return nil, err
	}
	if !updated {
		return nil, ErrCartItemNotFound
	}

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cart == nil {
		return nil, ErrCartNotFound
	}

	return cart, nil
}

func (s *CartService) RemoveCartItem(ctx context.Context, userID int, itemID int) error {
	removed, err := s.store.RemoveCartItem(ctx, userID, itemID)
	if err != nil {
		return err
	}
	if !removed {
		return ErrCartItemNotFound
	}

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return err
	}
	if cart != nil && len(cart.Items) == 0 {
		if err := s.store.DeleteUserCart(ctx, userID); err != nil {
			return err
		}
	}

	return nil
}
