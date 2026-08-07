package service

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
)

type ItemStore interface {
	GetItems(ctx context.Context, category, sort string) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	UpdateStock(ctx context.Context, id int, stock int) error
}

func (s *Service) GetItems(ctx context.Context, filter models.FilterRequest) ([]*models.Item, error) {

	return s.store.GetItems(ctx, filter.Category, filter.Sort)
}

func (s *Service) GetItemByID(ctx context.Context, id int) (*models.Item, error) {

	byID, err := s.store.GetItemByID(ctx, id)

	if err != nil {
		return nil, fmt.Errorf("get item by id: %w", err)
	}

	return byID, nil
}

func (s *Service) UpdateStock(ctx context.Context, id int, stock int) error {

	_, err2 := s.store.GetItemByID(ctx, id)
	if err2 != nil {
		return fmt.Errorf("get item by id: %w", err2)
	}

	if stock < 0 {
		return fmt.Errorf("stock must be greater than 0")
	}

	err := s.store.UpdateStock(ctx, id, stock)

	if err != nil {
		return fmt.Errorf("update stock: %w", err)

	}

	return nil
}
