package service

import "checkout-api/config"

type Store interface {
	ItemStore
	CartStore
	OrderStore
	IdempotencyStore
	AuthStore
	UserStore
}

type Service struct {
	store Store
	cfg   *config.Config
}

func NewService(store Store, cfg *config.Config) *Service {
	return &Service{
		store: store,
		cfg:   cfg,
	}
}
