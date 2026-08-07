package handler

import (
	"checkout-api/model"
)

type UserStore interface {
	GetItems() []*model.Item
	GetItem(id int) *model.Item
}

type UserService struct {
	userStore UserStore
}

func NewItemService(userStore ItemStore) *UserService {
	return &UserService{
		userStore: userStore,
	}
}
