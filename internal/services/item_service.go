package services

import (
	"context"

	"checkout-api/internal/models"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) (*models.Item, error)
}

type ItemService struct {
	store ItemStore
}

func NewItemService(store ItemStore) *ItemService {
	return &ItemService{store: store}
}

func (s *ItemService) GetItems(ctx context.Context) ([]*models.Item, error) {
	return s.store.GetItems(ctx)
}

func (s *ItemService) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	item, err := s.store.GetItem(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrItemNotFound
	}

	return item, nil
}
