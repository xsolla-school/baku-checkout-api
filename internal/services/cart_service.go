package services

import (
	"checkout-api/internal/models"
	"context"
	"errors"
	"fmt"
	"time"
)

var (
	ErrCartExists = errors.New("cart already exists")
	ErrEmptyCart  = errors.New("can't create empty cart")
)

// CartStore defines the interface for cart storage operations
type CartStore interface {
	GetUserCart(ctx context.Context, userID int) *models.Cart
	GetItem(ctx context.Context, id int) *models.Item
	GetItemsByIDs(ctx context.Context, ids []int) ([]*models.Item, error)
	CreateUserCart(ctx context.Context, cart *models.Cart)
}

// CartService handles the business logic for shopping carts.
type CartService struct {
	store CartStore
}

func NewCartService(s CartStore) *CartService {
	return &CartService{store: s}
}

func (s *CartService) CreateCart(ctx context.Context, userID int, requestItems []models.LineItem) (*models.Cart, error) {
	if s.store.GetUserCart(ctx, userID) != nil {
		return nil, ErrCartExists
	}
	if len(requestItems) == 0 {
		return nil, ErrEmptyCart
	}

	// Extract all requested Item IDs
	var itemIDs []int
	for _, item := range requestItems {
		itemIDs = append(itemIDs, item.ItemID)
	}

	// Fetch all items from the database in one query
	storeItems, err := s.store.GetItemsByIDs(ctx, itemIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch items")
	}

	// Build a map for instant O(1) lookups
	itemMap := make(map[int]*models.Item)
	for _, item := range storeItems {
		itemMap[item.ID] = item
	}

	var orderItems []models.LineItem
	for _, item := range requestItems {
		storeItem, exists := itemMap[item.ItemID]
		if !exists {
			return nil, fmt.Errorf("item %d not found", item.ItemID)
		}

		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: userID,
		Items:  orderItems,
	}

	s.store.CreateUserCart(ctx, userCart)

	return userCart, nil
}
