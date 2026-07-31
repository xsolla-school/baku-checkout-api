package store

import (
	"checkout-api/dto"
	"fmt"
	"sync"
	"time"
)

type IdempotencyKeyStore struct {
	mu   sync.Mutex
	Data map[string]*dto.PaymentResponse
}

func NewIdempotencyKeyStore() *IdempotencyKeyStore {
	return &IdempotencyKeyStore{
		Data: make(map[string]*dto.PaymentResponse),
	}
}

func (store *IdempotencyKeyStore) GetResponse(key string) *dto.PaymentResponse {
	store.mu.Lock()
	defer store.mu.Unlock()

	entry, ok := store.Data[key]
	if !ok {
		return nil
	}
	return entry
}

func (store *IdempotencyKeyStore) SaveResponse(key string, response *dto.PaymentResponse) {
	store.mu.Lock()
	defer store.mu.Unlock()

	store.Data[key] = response
}

func (store *IdempotencyKeyStore) StartCleanup(interval, ttl time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			store.cleanup(ttl)
		}
	}()
}

func (store *IdempotencyKeyStore) cleanup(ttl time.Duration) {
	fmt.Println("starting cleanup idempotency key from db")
	store.mu.Lock()
	defer store.mu.Unlock()

	for key, response := range store.Data {
		if time.Since(response.CreatedAt) > ttl {
			fmt.Println("deleting response from db", response)
			delete(store.Data, key)
		}
	}
}
