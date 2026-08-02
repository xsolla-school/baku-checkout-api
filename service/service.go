package service

import (
	"checkout-api/models"
	"context"
	"fmt"
)

type Store interface {
	GetItems(ctx context.Context, category, sort string) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
}

type Service struct {
	store Store
}

func (s *Service) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	return s.store.GetItemByID(ctx, id)
}

func (s *Service) CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error) {

	cart, err := s.store.CreateCart(ctx, userID, cartItems)

	if err != nil {
		return nil, fmt.Errorf("create cart: %w", err)
	}

	return cart, nil
}

func (s *Service) DeleteCart(userID int) {
	//TODO implement me
	panic("implement me")
}

func (s *Service) CreateOrder(ctx context.Context, userID int) (*models.Order, error) {
	//TODO implement me
	panic("implement me")
}

func (s *Service) UpdateCartItems(userID int, itemID int, quantity int) (*models.Cart, error) {
	//TODO implement me
	panic("implement me")
}

func (s *Service) GetOrderByID(id int) *models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *Service) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {

	cart, err := s.store.GetUserCart(ctx, userID)

	if err != nil {
		return nil, fmt.Errorf("get user cart: %w", err)
	}

	return cart, nil
}

func (s *Service) GetUserOrders(userID int) []*models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *Service) CancelOrder(orderId int) error {
	//TODO implement me
	panic("implement me")
}

func (s *Service) UpdateStock(id int, stock int) error {
	//TODO implement me
	panic("implement me")
}

func (s *Service) CheckIdempotencyKey(key string) *models.Order {
	//TODO implement me
	panic("implement me")
}

func (s *Service) AddIdempotencyKey(key string, order *models.Order) {
	//TODO implement me
	panic("implement me")
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) GetItems(ctx context.Context, filter models.FilterRequest) ([]*models.Item, error) {

	return s.store.GetItems(ctx, filter.Category, filter.Sort)
}
