package models

import "time"

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
}

type LineItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}

type Order struct {
	ID     int        `json:"id"`
	UserId int        `json:"user_id"`
	Items  []LineItem `json:"items"`
	Total  int        `json:"total"`
	Status string     `json:"status"`
}

type CreateOrderRequest struct {
	UserId    int        `json:"user_id"`
	LineItems []LineItem `json:"line_items"`
}

type Cart struct {
	ID        int        `json:"id"`
	UserId    int        `json:"user_id"`
	LineItems []LineItem `json:"items"`
	ExpiresAt time.Time  `json:"-"`
}

type CreateCartRequest struct {
	UserId int        `json:"user_id"`
	Items  []LineItem `json:"items"`
}

type PaymentRequest struct {
	UserId int        `json:"user_id"`
	Items  []LineItem `json:"items"`
}

type UpdateItemQuantity struct {
	UserId   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type DeleteItemFromCart struct {
	UserId int `json:"user_id"`
}

type PaymentResponse struct {
	PaymentId    int       `json:"payment_id"`
	Status       string    `json:"status"`
	UserId       int       `json:"user_id"`
	ExpiresAt    time.Time `json:"-"`
	RequiresHash string    `json:"-"`
}
