package postgres

import "errors"

var (
	ErrItemNotFound          = errors.New("postgres: record not found")
	ErrDuplicateKey          = errors.New("postgres: duplicate key violation")
	ErrInsufficientStock     = errors.New("postgres: insufficient stock")
	ErrCartEmpty             = errors.New("postgres: cart is empty")
	ErrOrderNotFound = errors.New("postgres: order not found")
)