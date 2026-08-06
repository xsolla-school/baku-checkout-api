package cache

import (
	"checkout-api/models"
	"context"
	"github.com/redis/go-redis/v9"
)

type Storage struct {
	ItemStore interface {
		Get(ctx context.Context, itemID int64) (*models.Item, error)
		Delete(ctx context.Context, itemId int64)
		Set(ctx context.Context, item *models.Item) error
	}
}

func NewRedisStorage(rbd *redis.Client) Storage {
	return Storage{
		ItemStore: &ItemStore{rdb: rbd},
	}
}
