package service

type Store interface {
	ItemStore
	CartStore
	OrderStore
	IdempotencyStore
	AuthStore
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}
