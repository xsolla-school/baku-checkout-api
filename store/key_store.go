package store

import "checkout-api/dto"

type IdempotencyKeyStore struct {
	Data map[string]*dto.PaymentResponse
}

func NewIdempotencyKeyStore() *IdempotencyKeyStore {
	return &IdempotencyKeyStore{
		Data: make(map[string]*dto.PaymentResponse),
	}
}

func (store IdempotencyKeyStore) GetResponse(key string) *dto.PaymentResponse {
	return store.Data[key]
}

func (store IdempotencyKeyStore) SaveResponse(key string, response *dto.PaymentResponse) {
	store.Data[key] = response
}
