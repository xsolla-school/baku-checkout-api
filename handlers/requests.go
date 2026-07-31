package handlers

import (
	"errors"
	"fmt"
)

type ItemRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

func (i ItemRequest) Validate() error {
	if i.ItemID <= 0 {
		return errors.New("item_id must be positive")
	}
	if i.Quantity <= 0 {
		return fmt.Errorf("item %d: quantity must be positive", i.ItemID)
	}
	return nil
}

type CreateOrderRequest struct {
	UserID int           `json:"user_id"`
	Items  []ItemRequest `json:"items"`
}

func (r CreateOrderRequest) Validate() error {
	if r.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	if len(r.Items) == 0 {
		return errors.New("order must contain at least one item")
	}
	for _, item := range r.Items {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateUserCartRequest struct {
	UserID int           `json:"user_id"`
	Items  []ItemRequest `json:"items"`
}

func (r CreateUserCartRequest) Validate() error {
	if r.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	if len(r.Items) == 0 {
		return errors.New("can't create empty cart")
	}
	for _, item := range r.Items {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (r UpdateCartItemRequest) Validate() error {
	if r.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	if r.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	return nil
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (r DeleteCartItemRequest) Validate() error {
	if r.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	return nil
}

type PlaceOrderRequest struct {
	UserID int `json:"user_id"`
}

func (r PlaceOrderRequest) Validate() error {
	if r.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	return nil
}
