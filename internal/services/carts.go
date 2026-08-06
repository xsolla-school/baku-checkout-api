package services

import (
	"checkout-api/internal/models"
	"checkout-api/internal/storage/postgres"
	"context"
	"errors"
	"fmt"
	"strings"
)

type CartStore interface {
	GetByUserID(ctx context.Context, userID int) (*models.Cart, error)
	AddOrUpdateItem(ctx context.Context, userID int, itemID string, quantity int) (*models.Cart, error)
	RemoveItem(ctx context.Context, userID int, itemID string) (*models.Cart, error)
	UpdateItemQuantity(ctx context.Context, userID int, itemID string, quantity int) (*models.Cart, error)
	ClearCart(ctx context.Context, userID int) error
}
type CartService struct {
	repo CartStore
}

func NewCartService(repo CartStore) *CartService {
	return &CartService{repo: repo}
}

func (s *CartService) GetCart(ctx context.Context, userID int) (*models.Cart, error) {
	cart, err := s.repo.GetByUserID(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrCartEmpty):
			return nil, fmt.Errorf("%w", ErrCartEmpty)
		
		default:
			return nil, fmt.Errorf("failed to get cart: %w", err)
		}
	}
	return cart, err
}
func (s *CartService) AddCartItem(ctx context.Context, userID int, itemID string, quantity int) (*models.Cart, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	if strings.TrimSpace(itemID) == "" {
		return nil, fmt.Errorf("%w: item id cannot be empty", ErrInvalidInput)
	}
	if quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than zero", ErrInvalidInput)
	}
	
	cart, err := s.repo.AddOrUpdateItem(ctx, userID, strings.TrimSpace(itemID), quantity)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		case errors.Is(err, postgres.ErrInsufficientStock):
			return nil, fmt.Errorf("%w", ErrInsufficientStock)
		
		default:
			return nil, fmt.Errorf("failed to add item to cart: %w", err)
		}
	}
	
	return cart, nil
}
func (s *CartService) RemoveCartItem(ctx context.Context, userID int, itemID string) (*models.Cart, error) {
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	if strings.TrimSpace(itemID) == "" {
		return nil, fmt.Errorf("%w: item id cannot be empty", ErrInvalidInput)
	}
	
	cart, err := s.repo.RemoveItem(ctx, userID, strings.TrimSpace(itemID))
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		case errors.Is(err, postgres.ErrCartEmpty):
			return nil, fmt.Errorf("%w", ErrCartEmpty)
		
		default:
			return nil, fmt.Errorf("failed to remove item from cart: %w", err)
		}
	}
	
	return cart, nil
}
type UpdateCartItemInput struct {
	UserID   int
	ItemID   string
	Quantity int
}
func (s *CartService) UpdateCartItem(
	ctx context.Context,
	input UpdateCartItemInput,
) (*models.Cart, error) {
	
	if input.UserID <= 0 {
		return nil, fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	
	if strings.TrimSpace(input.ItemID) == "" {
		return nil, fmt.Errorf("%w: item id cannot be empty", ErrInvalidInput)
	}
	
	if input.Quantity <= 0 {
		return nil, fmt.Errorf("%w: quantity must be greater than zero", ErrInvalidInput)
	}
	
	cart, err := s.repo.UpdateItemQuantity(ctx,
		input.UserID,
		strings.TrimSpace(input.ItemID),
		input.Quantity,
	)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		case errors.Is(err, postgres.ErrInsufficientStock):
			return nil, fmt.Errorf("%w", ErrInsufficientStock)
		
		default:
			return nil, fmt.Errorf("failed to update cart item: %w", err)
		}
	}
	
	return cart, nil
}
func (s *CartService) ClearCart(ctx context.Context, userID int) error {
	if userID <= 0 {
		return fmt.Errorf("%w: user id must be positive", ErrInvalidInput)
	}
	
	err := s.repo.ClearCart(ctx, userID)
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrCartEmpty):
			return fmt.Errorf("%w", ErrCartEmpty)
		
		default:
			return fmt.Errorf("failed to clear cart: %w", err)
		}
	}
	
	return nil
}
