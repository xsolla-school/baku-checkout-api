package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"checkout-api/models"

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

func itemCacheKey(id int) string {
	return fmt.Sprintf("items:%d", id)
}

func cartCacheKey(userID int) string {
	return fmt.Sprintf("cart:%d", userID)
}

func (s *RedisStore) GetCachedItems(ctx context.Context) ([]*models.Item, error) {
	data, err := s.client.Get(ctx, "items:all").Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var items []*models.Item
	if err := json.Unmarshal(data, &items); err != nil {
		return nil, err
	}
	return items, nil
}

func (s *RedisStore) GetCachedItem(ctx context.Context, id int) (*models.Item, error) {
	data, err := s.client.Get(ctx, itemCacheKey(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var item models.Item
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, err
	}
	return &item, nil
}

func (s *RedisStore) GetCachedCart(ctx context.Context, userID int) (*models.Cart, error) {
	data, err := s.client.Get(ctx, cartCacheKey(userID)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var cart models.Cart
	if err := json.Unmarshal(data, &cart); err != nil {
		return nil, err
	}
	return &cart, nil
}

func (s *RedisStore) CacheItems(ctx context.Context, items []*models.Item, ttl time.Duration) error {
	data, err := json.Marshal(items)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, "items:all", data, ttl).Err()
}

func (s *RedisStore) CacheItem(ctx context.Context, item *models.Item, ttl time.Duration) error {
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, itemCacheKey(item.ID), data, ttl).Err()
}

func (s *RedisStore) CacheCart(ctx context.Context, cart *models.Cart, ttl time.Duration) error {
	data, err := json.Marshal(cart)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, cartCacheKey(cart.UserID), data, ttl).Err()
}

func (s *RedisStore) InvalidateItems(ctx context.Context) error {
	return s.client.Del(ctx, "items:all").Err()
}

func (s *RedisStore) InvalidateItem(ctx context.Context, id int) error {
	return s.client.Del(ctx, itemCacheKey(id)).Err()
}

func (s *RedisStore) InvalidateCart(ctx context.Context, userID int) error {
	return s.client.Del(ctx, cartCacheKey(userID)).Err()
}
