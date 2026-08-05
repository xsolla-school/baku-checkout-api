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

func (s *RedisStore) GetItems(ctx context.Context) ([]*models.Item, error) {
	// TODO: implement
	return nil, nil
}

func (s *RedisStore) GetItem(ctx context.Context, id int) (*models.Item, error) {
	// TODO: implement
	return nil, nil
}

func (s *RedisStore) ItemInStock(ctx context.Context, itemID, needed int) (bool, error) {
	// TODO: implement
	return false, nil
}

func (s *RedisStore) IncreaseStock(ctx context.Context, itemID, amount int) error {
	// TODO: implement
	return nil
}

func (s *RedisStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	// TODO: implement
	return nil, nil
}

func (s *RedisStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	// TODO: implement
	return nil
}

func (s *RedisStore) GetUserCart(ctx context.Context, userID int) (*models.Cart, error) {
	// TODO: implement
	return nil, nil
}

func (s *RedisStore) DeleteUserCart(ctx context.Context, userID int) error {
	// TODO: implement
	return nil
}

func (s *RedisStore) UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error) {
	// TODO: implement
	return false, nil
}

func (s *RedisStore) RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error) {
	// TODO: implement
	return false, nil
}

func (s *RedisStore) CreateIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error {
	// TODO: implement
	return nil
}

func (s *RedisStore) GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error) {
	// TODO: implement
	return nil, nil
}

func (s *RedisStore) DeleteIdempotencyRecord(ctx context.Context, key string) error {
	// TODO: implement
	return nil
}

func (s *RedisStore) CreateUser(ctx context.Context, username, passwordHash string) (*models.User, error) {
	// TODO: implement
	return nil, nil
}
