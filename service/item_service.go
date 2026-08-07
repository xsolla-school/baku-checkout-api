package service

import (
	"checkout-api/model"
	"errors"
	"sort"
	"strings"
)

type ItemStore interface {
	GetItems() []*model.Item
	GetItem(id int) *model.Item
}

type ItemService struct {
	itemStore ItemStore
}

func NewItemService(itemStore ItemStore) *ItemService {
	return &ItemService{
		itemStore: itemStore,
	}
}

func (service *ItemService) GetItem(id int) (*model.Item, error) {
	if id <= 0 {
		return nil, errors.New("invalid item id")
	}

	item := service.itemStore.GetItem(id)
	if item == nil {
		return nil, errors.New("item not found")
	}

	return item, nil
}

func (service *ItemService) GetItems(category, sortBy string) []*model.Item {
	items := service.itemStore.GetItems()

	if category != "" {
		filtered := make([]*model.Item, 0)

		for _, item := range items {
			if strings.EqualFold(item.Category, category) {
				filtered = append(filtered, item)
			}
		}

		items = filtered
	}

	if sortBy != "" {
		sorted := make([]*model.Item, len(items))
		copy(sorted, items)

		switch sortBy {
		case "price":
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Price < sorted[j].Price
			})

		case "-price":
			sort.Slice(sorted, func(i, j int) bool {
				return sorted[i].Price > sorted[j].Price
			})

		case "name":
			sort.Slice(sorted, func(i, j int) bool {
				return strings.ToLower(sorted[i].Name) <
					strings.ToLower(sorted[j].Name)
			})
		}
		items = sorted
	}
	return items
}
