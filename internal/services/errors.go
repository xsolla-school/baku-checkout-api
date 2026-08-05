package services

import "errors"

var (
	ErrItemUnavailable       = errors.New("requested resource was not found")
	ErrInvalidInput          = errors.New("invalid input parameter")
	ErrCartEmpty             = errors.New("cart is empty")
	ErrResourceAlreadyExists = errors.New("the key is duplicate")
	ErrInsufficientStock     = errors.New("insufficient stock")
	ErrOrderNotFound    = errors.New("order not found")
)
