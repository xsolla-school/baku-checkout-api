package store

import (
	"github.com/jackc/pgx/v5"
)

type Store struct {
	conn *pgx.Conn
}

func NewStore(conn *pgx.Conn) *Store {
	s := &Store{
		conn: conn,
	}
	return s
}
