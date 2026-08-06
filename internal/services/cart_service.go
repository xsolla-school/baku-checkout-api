package services

import (
	"context"
	"errors"
	"fmt"
	"time"

	"checkout-api/internal/models"
	storage "checkout-api/internal/storage"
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
		if !errors.Is(err, storage.ErrCartNotFound) {
			return nil, fmt.Errorf("get user cart: %w", err)
		}
	} else if existingCart != nil {
		return nil, fmt.Errorf("create cart: %w", ErrCartAlreadyExists)
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("create cart: %w", ErrNoItems)
	}

	orderItems := make([]models.LineItem, 0, len(items))
	for _, item := range items {
		storeItem, err := s.store.GetItem(ctx, item.ItemID)
		if err != nil {
			if errors.Is(err, storage.ErrItemNotFound) {
				return nil, fmt.Errorf("get item: %w", ErrItemNotFound)
			}
			return nil, fmt.Errorf("get item: %w", err)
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
		return nil, fmt.Errorf("create user cart: %w", err)
	}

	return cart, nil
}

func (s *CartService) GetCart(ctx context.Context, userID int) (*models.Cart, error) {
	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrCartNotFound) {
			return nil, fmt.Errorf("get cart: %w", ErrCartNotFound)
		}
		return nil, fmt.Errorf("get cart: %w", err)
	}

	return cart, nil
}

func (s *CartService) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error) {
	updated, err := s.store.UpdateCartItem(ctx, userID, itemID, quantity)
	if err != nil {
		if errors.Is(err, storage.ErrCartNotFound) {
			return nil, fmt.Errorf("update cart item: %w", ErrCartNotFound)
		}
		if errors.Is(err, storage.ErrCartItemNotFound) {
			return nil, fmt.Errorf("update cart item: %w", ErrCartItemNotFound)
		}
		return nil, fmt.Errorf("update cart item: %w", err)
	}
	if !updated {
		return nil, fmt.Errorf("update cart item: %w", ErrCartItemNotFound)
	}

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrCartNotFound) {
			return nil, fmt.Errorf("get cart after update: %w", ErrCartNotFound)
		}
		return nil, fmt.Errorf("get cart after update: %w", err)
	}

	return cart, nil
}

func (s *CartService) RemoveCartItem(ctx context.Context, userID int, itemID int) error {
	removed, err := s.store.RemoveCartItem(ctx, userID, itemID)
	if err != nil {
		if errors.Is(err, storage.ErrCartNotFound) {
			return fmt.Errorf("remove cart item: %w", ErrCartNotFound)
		}
		if errors.Is(err, storage.ErrCartItemNotFound) {
			return fmt.Errorf("remove cart item: %w", ErrCartItemNotFound)
		}
		return fmt.Errorf("remove cart item: %w", err)
	}
	if !removed {
		return fmt.Errorf("remove cart item: %w", ErrCartItemNotFound)
	}

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		if errors.Is(err, storage.ErrCartNotFound) {
			return nil
		}
		return fmt.Errorf("get cart after remove: %w", err)
	}
	if cart != nil && len(cart.Items) == 0 {
		if err := s.store.DeleteUserCart(ctx, userID); err != nil {
			return fmt.Errorf("delete empty cart: %w", err)
		}
	}

	return nil
}
