package service

import (
	"checkout-api/models"
	"checkout-api/store"
	"errors"
	"fmt"
	"time"
)

var (
	ErrCartExists = errors.New("cart already exists")
	ErrEmptyCart  = errors.New("can't create empty cart")
)

// CartService handles the business logic for shopping carts.
type CartService struct {
	store *store.Store
}

func NewCartService(s *store.Store) *CartService {
	return &CartService{store: s}
}

func (s *CartService) CreateCart(userID int, requestItems []models.LineItem) (*models.Cart, error) {
	if s.store.GetUserCart(userID) != nil {
		return nil, ErrCartExists
	}
	if len(requestItems) == 0 {
		return nil, ErrEmptyCart
	}

	var orderItems []models.LineItem
	for _, item := range requestItems {
		storeItem := s.store.GetItem(item.ItemID)
		if storeItem == nil {
			return nil, fmt.Errorf("item not found")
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

	s.store.CreateUserCart(userCart)

	return userCart, nil
}
