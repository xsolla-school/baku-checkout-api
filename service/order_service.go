package service

import "checkout-api/model"

type OrderStore interface {
	GetItems() []*model.Order
	GetItem(id int) *model.Order
}

type OrderService struct {
	orderStore OrderStore
}

func NewOrderService(orderStore OrderStore) *OrderService {
	return &OrderService{
		orderStore: orderStore,
	}
}
