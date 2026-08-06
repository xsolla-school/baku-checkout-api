package store

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisStore struct {
	rdb *redis.Client
}

func NewRedisStore(redis *redis.Client) *RedisStore {
	s := &RedisStore{
		rdb: redis,
	}
	return s
}

const (
	itemKeyPrefix = "items:"
	itemIndexKey  = "items:index"
	itemIDCounter = "items:next_id"
)

var ErrItemNotFound = errors.New("item not found")

func itemKey(ID int) string {
	return itemKeyPrefix + strconv.Itoa(ID)
}

func (s *RedisStore) CreateItem(ctx context.Context, item *models.Item) error {
	id, err := s.rdb.Incr(ctx, itemIDCounter).Result()
	if err != nil {
		return fmt.Errorf("failed to generate ID: %w", err)
	}

	item.ID = int(id)
	item.CreatedAt = time.Now()

	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	if err := s.rdb.Set(ctx, itemKey(item.ID), data, 0).Err(); err != nil {
		return fmt.Errorf("failed to save item: %w", err)
	}

	if err := s.rdb.ZAdd(ctx, itemIndexKey, redis.Z{
		Score:  float64(item.CreatedAt.Unix()),
		Member: strconv.Itoa(item.ID),
	}).Err(); err != nil {
		return fmt.Errorf("failed to index item: %w", err)
	}

	return nil
}

func (s *RedisStore) GetItem(ctx context.Context, ID int) (*models.Item, error) {
	data, err := s.rdb.Get(ctx, itemKey(ID)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, ErrItemNotFound
		}
		return nil, fmt.Errorf("failed to get item: %w", err)
	}

	var item models.Item
	if err := json.Unmarshal(data, &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal item: %w", err)
	}

	return &item, nil
}

func (s *RedisStore) UpdateItem(ctx context.Context, item *models.Item) error {
	existing, err := s.GetItem(ctx, item.ID)
	if err != nil {
		return err
	}
	item.CreatedAt = existing.CreatedAt

	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	if err := s.rdb.Set(ctx, itemKey(item.ID), data, 0).Err(); err != nil {
		return fmt.Errorf("failed to update item: %w", err)
	}

	return nil
}

func (s *RedisStore) DeleteItem(ctx context.Context, ID int) error {
	delCmd := s.rdb.Del(ctx, itemKey(ID))
	if err := delCmd.Err(); err != nil {
		return fmt.Errorf("failed to delete item: %w", err)
	}
	if delCmd.Val() == 0 {
		return ErrItemNotFound
	}
	return nil
}

func (s *RedisStore) ListItems(ctx context.Context) ([]*models.Item, error) {
	ids, err := s.rdb.ZRange(ctx, itemIndexKey, 0, -1).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get keys: %w", err)
	}
	if len(ids) == 0 {
		return []*models.Item{}, nil
	}

	keys := make([]string, len(ids))
	for i, id := range ids {
		keys[i] = itemKeyPrefix + id
	}

	results, err := s.rdb.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get items: %w", err)
	}

	items := make([]*models.Item, 0, len(results))
	for _, r := range results {
		if r == nil {
			continue
		}
		var item *models.Item
		if err := json.Unmarshal([]byte(r.(string)), &item); err != nil {
			return nil, fmt.Errorf("failed to unmarshal item: %w", err)
		}
		items = append(items, item)
	}
	return items, nil
}
