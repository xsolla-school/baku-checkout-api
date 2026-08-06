package services

import (
	"context"
	"errors"
	"fmt"

	"checkout-api/internal/models"
	storage "checkout-api/internal/storage"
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
	items, err := s.store.GetItems(ctx)
	if err != nil {
		return nil, fmt.Errorf("get items: %w", err)
	}

	return items, nil
}

func (s *ItemService) GetItemByID(ctx context.Context, id int) (*models.Item, error) {
	item, err := s.store.GetItem(ctx, id)
	if err != nil {
		if errors.Is(err, storage.ErrItemNotFound) {
			return nil, fmt.Errorf("get item by id: %w", ErrItemNotFound)
		}
		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return item, nil
}
