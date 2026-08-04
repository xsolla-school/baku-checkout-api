package store

import (
	"checkout-api/models"
	"context"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
	}
}

// GetItems returns all available items.
func (s *RedisStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	// TODO: implement
	return nil, nil
}

// GetItem returns a single item by ID, or nil if not found.
func (s *RedisStore) GetItem(id int) *models.Item {
	// TODO: query a single item with conn.QueryRow()
	return nil
}

func (s *RedisStore) CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order {
	// TODO: create an order in a transaction
	// Use a context.Context passed as the first argument from your method
	return nil
}

func (s *RedisStore) CreateUserCart(cart *models.Cart) {
	// TODO: implement
}

func (s *RedisStore) GetUserCart(userID int) *models.Cart {
	// TODO: implement
	return nil
}

func (s *RedisStore) DeleteUserCart(userID int) {
	// TODO: implement
}

func (s *RedisStore) UpdateCartItem(userID int, itemID int, quantity int) bool {
	// TODO: implement
	return false
}

func (s *RedisStore) RemoveCartItem(userID int, itemID int) bool {
	// TODO: implement
	return false
}
