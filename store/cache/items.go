package cache

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"time"
)

type ItemStore struct {
	rdb *redis.Client
}

const ItemExpTime = time.Minute

func (s *ItemStore) Get(ctx context.Context, itemID int64) (*models.Item, error) {
	cacheKey := fmt.Sprintf("item-%d", itemID)

	data, err := s.rdb.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		return nil, nil
	} else if err != nil {
		return nil, err
	}

	var item models.Item
	if data != "" {
		err := json.Unmarshal([]byte(data), &item)
		if err != nil {
			return nil, err
		}
	}

	return &item, nil
}

//	func (s *ItemStore) Set(ctx context.Context, user *models.Item) error {
//		cacheKey := fmt.Sprintf("user-%d", user.ID)
//
//		json, err := json.Marshal(user)
//		if err != nil {
//			return err
//		}
//
//		return s.rdb.HSetEX(ctx, cacheKey, json, UserExpTime).Err()
//	}
func (s *ItemStore) Set(ctx context.Context, item *models.Item) error {
	cacheKey := fmt.Sprintf("item-%d", item.ID)

	data, err := json.Marshal(item)
	if err != nil {
		return err
	}

	return s.rdb.Set(ctx, cacheKey, data, ItemExpTime).Err()
}

//func (s *ItemStore) Delete(ctx context.Context, itemId int64) {
//	cacheKey := fmt.Sprintf("user-%d", itemId)
//	s.rdb.Del(ctx, cacheKey)
//}

func (s *ItemStore) Delete(ctx context.Context, itemID int64) {
	cacheKey := fmt.Sprintf("item-%d", itemID)
	s.rdb.Del(ctx, cacheKey)
}
