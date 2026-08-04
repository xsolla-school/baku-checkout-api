package postgres

import (
	"context"
	
	"github.com/jackc/pgx/v5/pgxpool"
)

type ItemStore struct {
	db *pgxpool.Pool
}

func NewItemStore(db *pgxpool.Pool) *ItemStore  {
	return &ItemStore{db: db}
}

func (s *ItemStore) Create(ctx context.Context,name,category string,price float64){

}

