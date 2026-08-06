package handlers

import (
	"errors"
	"fmt"
	"net/mail"
)

type CreateUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r CreateUserRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email is required")
	}
	if _, err := mail.ParseAddress(r.Email); err != nil {
		return errors.New("email is invalid")
	}
	if r.Password == "" {
		return errors.New("password is required")
	}
	return nil
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) Validate() error {
	if r.Email == "" {
		return errors.New("email is required")
	}
	if r.Password == "" {
		return errors.New("password is required")
	}
	return nil
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token"`
}

func (r RefreshRequest) Validate() error {
	if r.RefreshToken == "" {
		return errors.New("refresh_token is required")
	}
	return nil
}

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
	Items []ItemRequest `json:"items"`
}

func (r CreateOrderRequest) Validate() error {
	if len(r.Items) == 0 {
		return errors.New("can't create empty order")
	}
	for _, item := range r.Items {
		if err := item.Validate(); err != nil {
			return err
		}
	}
	return nil
}

type CreateUserCartRequest struct {
	Items []ItemRequest `json:"items"`
}

func (r CreateUserCartRequest) Validate() error {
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
	Quantity int `json:"quantity"`
}

func (r UpdateCartItemRequest) Validate() error {
	if r.Quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	return nil
}
