package storage

import (
	"checkout-api/internal/models"
	"context"
	"fmt"
	"time"
)

// GetIdempotencyRecord fetches a previously saved response for duplicate requests
func (s *PostgresStore) GetIdempotencyRecord(ctx context.Context, key string) *models.IdempotencyRecord {
	record := &models.IdempotencyRecord{}
	q := Query{DBTX: s.pool}

	// fetch the record
	err := q.GetIdempotencyRecord(ctx, key).Scan(&record.ResponseCode, &record.ResponseBody, &record.RequestBody, &record.CreatedAt)
	if err != nil {
		return nil // record doesn't exist
	}

	if time.Since(record.CreatedAt) > 24*time.Hour {
		// If the record is older than 24 hours, we consider it expired and delete it.
		q.DeleteExpiredIdempotencyKeys(ctx)
		return nil
	}

	return record
}

// SaveIdempotencyRecord updates the pending reservation with the final API response
func (s *PostgresStore) SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) {
	q := Query{DBTX: s.pool}
	// Update the placeholder row we created during ReserveIdempotencyKey
	_, err := q.UpdateIdempotencyRecord(ctx, record.ResponseCode, record.ResponseBody, record.RequestBody, key)

	if err != nil {
		fmt.Printf("failed to save idempotency record: %v\n", err)
	}
}

// ReserveIdempotencyKey acts as a distributed lock. It tries to insert a pending record.
func (s *PostgresStore) ReserveIdempotencyKey(ctx context.Context, key string) bool {
	// Try to reserve the key. If it already exists, Postgres throws a unique constraint error.
	q := Query{DBTX: s.pool}
	_, err := q.InsertIdempotencyKey(ctx, key)

	// If err == nil, we successfully reserved it! If there's an error, someone else beat us to it.
	return err == nil
}
