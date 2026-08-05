package services

import (
	"checkout-api/internal/storage/postgres"
	"context"
	"errors"
	"fmt"
	"strings"
	
	"checkout-api/internal/models"
	
	"github.com/google/uuid"
)

type ItemService struct {
	repo *postgres.ItemRepository
}

func NewItemService(repo *postgres.ItemRepository) *ItemService {
	return &ItemService{repo: repo}
}

type CreateItemInput struct {
	Name     string
	Category string
	Price    float64
	Stock    int
}

func (s *ItemService) CreateItem(ctx context.Context, input CreateItemInput) (*models.Item, error) {
	
	if strings.TrimSpace(input.Name) == "" {
		return nil, fmt.Errorf("%w: item name cannot be empty", ErrInvalidInput)
	}
	if input.Price <= 0 {
		return nil, fmt.Errorf("%w: price must be greater than zero", ErrInvalidInput)
	}
	if input.Stock < 0 {
		return nil, fmt.Errorf("%w: stock cannot be negative", ErrInvalidInput)
	}
	
	item, err := s.repo.Create(ctx, postgres.CreateItemParams{
		ID:       uuid.NewString(),
		Name:     strings.TrimSpace(input.Name),
		Category: strings.TrimSpace(input.Category),
		Price:    input.Price,
		Stock:    input.Stock,
	})
	if err != nil {
		if errors.Is(err, postgres.ErrDuplicateKey) {
			return nil, fmt.Errorf("%w: item with this name already exists", ErrResourceAlreadyExists)
		}
		return nil, fmt.Errorf("failed to create item: %w", err)
	}
	return item, nil
}

func (s *ItemService) GetItemByID(ctx context.Context, id string) (*models.Item, error) {
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err,postgres.ErrItemNotFound){
			return nil, fmt.Errorf("%w: item not found", ErrItemUnavailable)
		}
		return nil, fmt.Errorf("failed to get item: %w",err)
	}
	return item,nil
}

type UpdateItemInput struct {
	ID       string
	Name     string
	Category string
	Price    float64
	Stock    int
}

func (s *ItemService) UpdateItem(ctx context.Context, input UpdateItemInput) (*models.Item, error) {
	if strings.TrimSpace(input.ID) == "" {
		return nil, fmt.Errorf("%w: invalid item id", ErrInvalidInput)
	}
	if input.Price <= 0 {
		return nil, fmt.Errorf("%w: price must be greater than zero", ErrInvalidInput)
	}
	if input.Stock < 0 {
		return nil, fmt.Errorf("%w: stock cannot be negative", ErrInvalidInput)
	}
	
	item, err := s.repo.Update(ctx, postgres.UpdateItemParams{
		ID:       input.ID,
		Name:     strings.TrimSpace(input.Name),
		Category: strings.TrimSpace(input.Category),
		Price:    input.Price,
		Stock:    input.Stock,
	})
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		case errors.Is(err, postgres.ErrDuplicateKey):
			return nil, fmt.Errorf("%w", ErrResourceAlreadyExists)
		
		default:
			return nil, fmt.Errorf("failed to update item: %w", err)
		}
	}
	return item,nil
}

func (s *ItemService) DeleteItem(ctx context.Context, id string) error {
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("%w: invalid item id", ErrInvalidInput)
	}
	
	err := s.repo.Delete(ctx, strings.TrimSpace(id))
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return fmt.Errorf("%w", ErrItemUnavailable)
		
		default:
			return fmt.Errorf("failed to delete item: %w", err)
		}
	}
	
	return nil
}


func (s *ItemService) FilterItemsByCategoryAndSortBy(ctx context.Context, category, sortBy string) ([]*models.Item, error) {
	items, err := s.repo.List(ctx, postgres.ListItemsFilter{
		Category: strings.TrimSpace(category),
		SortBy:   strings.TrimSpace(sortBy),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list items: %w", err)
	}
	
	return items, nil
}
type PatchItemInput struct {
	ID       string
	Name     *string
	Category *string
	Price    *float64
	Stock    *int
}

func (s *ItemService) PatchItem(ctx context.Context, input PatchItemInput) (*models.Item, error) {
	if strings.TrimSpace(input.ID) == "" {
		return nil, fmt.Errorf("%w: invalid item id", ErrInvalidInput)
	}
	
	item, err := s.repo.Patch(ctx, postgres.PatchItemParams{
		ID:       input.ID,
		Name:     input.Name,
		Category: input.Category,
		Price:    input.Price,
		Stock:    input.Stock,
	})
	
	if err != nil {
		switch {
		case errors.Is(err, postgres.ErrItemNotFound):
			return nil, fmt.Errorf("%w", ErrItemUnavailable)
		
		case errors.Is(err, postgres.ErrDuplicateKey):
			return nil, fmt.Errorf("%w", ErrResourceAlreadyExists)
		
		default:
			return nil, fmt.Errorf("failed to patch item: %w", err)
		}
	}
	
	return item, nil
}