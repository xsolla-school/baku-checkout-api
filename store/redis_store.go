package store

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"log"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisCache struct {
	client *redis.Client
}

func NewRedisCache(addr string) *RedisCache {
	return &RedisCache{
		client: redis.NewClient(&redis.Options{Addr: addr}),
	}
}

func itemKey(id int) string {
	return "item:" + strconv.Itoa(id)
}

// Insert/Update — same operation in Redis
func (r *RedisCache) SetItem(item *models.Item) error {
	ctx := context.Background()
	data, err := json.Marshal(item)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, itemKey(item.ID), data, 5*time.Minute).Err()
}

// Retrieve
func (r *RedisCache) GetItem(id int) *models.Item {
	ctx := context.Background()
	data, err := r.client.Get(ctx, itemKey(id)).Bytes()
	if err != nil {
		if err != redis.Nil {
			log.Printf("RedisCache.GetItem: %v", err)
		}
		return nil // cache miss (or error) — caller falls back to Postgres
	}
	var item models.Item
	if err := json.Unmarshal(data, &item); err != nil {
		log.Printf("RedisCache.GetItem: unmarshal: %v", err)
		return nil
	}
	return &item
}

// Delete
func (r *RedisCache) DeleteItem(id int) error {
	ctx := context.Background()
	return r.client.Del(ctx, itemKey(id)).Err()
}
