package store

import "errors"

var (
	ErrItemNotFound      = errors.New("storage: item not found")
	ErrCartNotFound      = errors.New("storage: cart not found")
	ErrCartItemNotFound  = errors.New("storage: cart item not found")
	ErrUserNotFound      = errors.New("storage: user not found")
	ErrInsufficientStock = errors.New("storage: insufficient stock")
)
