package store

import (
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	idempotencyTTL = 24 * time.Hour
	cartTTL        = 30 * time.Minute
)

type Store struct {
	pool  *pgxpool.Pool
	query *Query
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{
		pool:  pool,
		query: NewQuery(pool),
	}
}
