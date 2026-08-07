package store

import "github.com/jackc/pgx/v5/pgxpool"

type PostgresStore struct {
	conn *pgxpool.Pool
}

func NewPostgresStore(conn *pgxpool.Pool) *PostgresStore {
	s := &PostgresStore{
		conn: conn,
	}

	return s
}
