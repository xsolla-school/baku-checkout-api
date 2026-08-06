package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"checkout-api/models"

	"github.com/redis/go-redis/v9"
)

var ErrTokenNotFound = errors.New("refresh token not found")

type RedisStore struct {
	client *redis.Client
}

func NewRedisStore(client *redis.Client) *RedisStore {
	return &RedisStore{
		client: client,
	}
}

func itemCacheKey(id int) string {
	return fmt.Sprintf("items:%d", id)
}

func cartCacheKey(userID int) string {
	return fmt.Sprintf("cart:%d", userID)
}

func refreshTokenKey(hash string) string {
	return fmt.Sprintf("refresh:%s", hash)
}

func (s *RedisStore) SaveRefreshToken(ctx context.Context, userID int, hash string, ttl time.Duration) error {
	return s.client.Set(ctx, refreshTokenKey(hash), userID, ttl).Err()
}

func (s *RedisStore) GetRefreshTokenUserID(ctx context.Context, hash string) (int, error) {
	val, err := s.client.Get(ctx, refreshTokenKey(hash)).Result()
	if err == redis.Nil {
		return 0, ErrTokenNotFound
	}
	if err != nil {
		return 0, err
	}

	userID, err := strconv.Atoi(val)
	if err != nil {
		return 0, err
	}
	return userID, nil
}

func (s *RedisStore) DeleteRefreshToken(ctx context.Context, hash string) error {
	return s.client.Del(ctx, refreshTokenKey(hash)).Err()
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
	// redis.Nil when the key doesn't exist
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
