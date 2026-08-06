package service

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

type CartStore interface {
	CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	GetCartItems(ctx context.Context, cartID int) ([]models.CartItem, error)
	DeleteCart(ctx context.Context, userID int) error
	UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error)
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

func (s *Service) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {

	cart, err := s.store.GetUserCart(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	return cart, nil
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
