package services

import (
	"checkout-api/internal/models"
	"context"
	"errors"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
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
