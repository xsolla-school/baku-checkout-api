package store

import (
	"checkout-api/models"
	"database/sql"
	"sync"
)

type Store struct {
	db             *sql.DB
	mu             sync.RWMutex
	Items          map[int]*models.Item
	Orders         map[int]*models.Order
	Carts          map[int]*models.Cart
	IdempotencyMap map[string]*models.IdempotencyRecord
	NextOrderId    int
}

func NewStore(db *sql.DB) *Store {
	return &Store{
		db:             db,
		Items:          make(map[int]*models.Item),
		Orders:         make(map[int]*models.Order),
		Carts:          make(map[int]*models.Cart),
		IdempotencyMap: make(map[string]*models.IdempotencyRecord),
		NextOrderId:    1,
	}
}
