package services

import (
	models2 "checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"
)

type CartStore interface {
	GetUserCart(ctx context.Context, userID int) (*models2.Cart, error)
	CreateUserCart(ctx context.Context, cart *models2.Cart) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	AddToCart(ctx context.Context, userID int, item models2.LineItem) error
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	DeleteUserCart(ctx context.Context, userID int) error
	GetItemByID(ctx context.Context, id int) (*models2.Item, error)
}

type CartService struct {
	store CartStore
}

func NewCartService(s CartStore) *CartService {
	return &CartService{store: s}
}

func (s *CartService) GetCart(ctx context.Context, userID int) (*models2.Cart, error) {
	if userID <= 0 {
		return nil, errors.New("invalid user id")
	}

	cart, err := s.store.GetUserCart(ctx, userID)

	if err != nil {
		return nil, err
	}

	// Business rule:
	// if user has no cart, return empty cart
	if cart == nil {
		return &models2.Cart{
			UserID: userID,
			Items:  []models2.LineItem{},
		}, nil
	}

	return cart, nil
}

func (s *CartService) CreateCart(ctx context.Context, userID int, items []struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}) (*models2.Cart, error) {
	existingCart, err := s.store.GetUserCart(ctx, userID)
	if err == nil && existingCart != nil {
		return nil, fmt.Errorf("cart already exists")
	}

	if len(items) == 0 {
		return nil, fmt.Errorf("can't create empty cart")
	}

	lineItems := make([]models2.LineItem, 0, len(items))
	for _, item := range items {
		storeItem, err := s.store.GetItemByID(ctx, item.ItemID)
		if err != nil || storeItem == nil {
			return nil, fmt.Errorf("item %d not found: %w", item.ItemID, err)
		}
		lineItems = append(lineItems, models2.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models2.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: userID,
		Items:  lineItems,
	}

	if err := s.store.CreateUserCart(ctx, userCart); err != nil {
		return nil, err
	}
	return userCart, nil
}

func (s *CartService) AddItem(ctx context.Context, userID int, itemID int, quantity int) (*models2.Cart, error) {
	storeItem, err := s.store.GetItemByID(ctx, itemID)
	if err != nil || storeItem == nil {
		return nil, fmt.Errorf("item %d not found: %w", itemID, err)
	}

	if storeItem.Stock < quantity {
		return nil, fmt.Errorf("insufficient stock for item %d: requested %d, available %d", itemID, quantity, storeItem.Stock)
	}

	lineItem := models2.LineItem{
		ItemID:   itemID,
		Quantity: quantity,
		Price:    storeItem.Price,
	}

	if err := s.store.AddToCart(ctx, userID, lineItem); err != nil {
		return nil, err
	}

	return s.store.GetUserCart(ctx, userID)
}

func (s *CartService) UpdateItem(ctx context.Context, userID int, itemID int, quantity int) (*models2.Cart, error) {
	success, err := s.store.UpdateCartItem(ctx, userID, itemID, quantity)
	if err != nil {
		return nil, err
	}
	if !success {
		return nil, fmt.Errorf("item not found in cart or cart does not exist")
	}
	return s.store.GetUserCart(ctx, userID)
}

func (s *CartService) RemoveItem(ctx context.Context, userID int, itemID int) (*models2.Cart, error) {
	success, err := s.store.RemoveCartItem(ctx, userID, itemID)
	if err != nil {
		return nil, err
	}
	if !success {
		return nil, fmt.Errorf("item not found in cart or cart does not exist")
	}

	cart, err := s.store.GetUserCart(ctx, userID)
	if err != nil {
		return nil, err
	}
	if cart != nil && len(cart.Items) == 0 {
		s.store.DeleteUserCart(ctx, userID)
		return nil, nil
	}
	return cart, nil
}

func (s *CartService) ClearCart(ctx context.Context, userID int) error {
	if userID <= 0 {
		return errors.New("invalid user id")
	}

	cart, err := s.store.GetUserCart(ctx, userID)

	if err != nil {
		return err
	}

	if cart == nil {
		return errors.New("cart not found")
	}

	return s.store.DeleteUserCart(ctx, userID)
}
