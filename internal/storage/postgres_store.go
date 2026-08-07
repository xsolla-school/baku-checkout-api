package storage

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresStore is an in-memory store for items and orders.
type PostgresStore struct {
	pool *pgxpool.Pool // Change from conn *pgx.Conn
}

// NewPostgresStore creates a Store pre-loaded with seed data.
func NewPostgresStore(pool *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		pool: pool,
	}
	return s
}

// StartGarbageCollector runs continuously in the background to delete expired DB records
func (s *PostgresStore) StartGarbageCollector(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()

	q := Query{DBTX: s.pool}

	for {
		select {
		case <-ctx.Done():
			return // Stop the goroutine if the app shuts down
		case <-ticker.C:
			// Actively wipe the database of expired rows
			q.DeleteExpiredCarts(ctx)
			q.DeleteExpiredIdempotencyKeys(ctx)
		}
	}
}
