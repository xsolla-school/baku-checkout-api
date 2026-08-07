package services

import (
	"checkout-api/internal/models"
	"context"
	"errors"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateItem(ctx context.Context, item *models.Item) error
	UpdateItem(ctx context.Context, item *models.Item) error
	DeleteItem(ctx context.Context, id int) error
}

type ItemService struct {
	store ItemStore
}

func NewItemService(s ItemStore) *ItemService {
	return &ItemService{store: s}
}

func (s *ItemService) GetAllItems(ctx context.Context) ([]*models.Item, error) {
	items, err := s.store.GetItems(ctx)

	if err != nil {
		return nil, err
	}

	return items, nil
}

func (s *ItemService) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	if id <= 0 {
		return nil, errors.New("invalid item id")
	}

	item, err := s.store.GetItemByID(ctx, id)

	if err != nil {
		return nil, err
	}

	return item, nil
}

func (s *ItemService) CreateItem(ctx context.Context, item *models.Item) error {
	return s.store.CreateItem(ctx, item)
}

func (s *ItemService) UpdateItem(ctx context.Context, item *models.Item) error {
	return s.store.UpdateItem(ctx, item)
}

func (s *ItemService) DeleteItem(ctx context.Context, id int) error {
	return s.store.DeleteItem(ctx, id)
}
