package store

import (
	"checkout-api/models"
	"time"
)

func (store *Store) GetIdempotencyRecord(key string) *models.IdempotencyRecord {
	store.mu.Lock()
	defer store.mu.Unlock()

	rec, exists := store.IdempotencyMap[key]
	if !exists {
		return nil
	}

	if time.Since(rec.CreatedAt) > 24*time.Hour {
		delete(store.IdempotencyMap, key)
		return nil
	}

	return rec
}

func (store *Store) SaveIdempotencyRecord(key string, statusCode int, body []byte) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if store.IdempotencyMap == nil {
		store.IdempotencyMap = make(map[string]*models.IdempotencyRecord)
	}

	store.IdempotencyMap[key] = &models.IdempotencyRecord{
		StatusCode:   statusCode,
		ResponseBody: body,
		CreatedAt:    time.Now(),
	}
}
