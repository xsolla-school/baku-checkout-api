package store

import "errors"

var (
	// ErrUsernameTaken is returned when a username already exists.
	ErrUsernameTaken = errors.New("username already taken")
	// ErrCartExists is returned when a user already has a cart.
	ErrCartExists = errors.New("cart already exists")
	// ErrInsufficientStock is returned when an order exceeds available stock.
	ErrInsufficientStock = errors.New("insufficient stock")
	// ErrItemNotFound is returned when an order references a nonexistent item.
	ErrItemNotFound = errors.New("item not found")
)
