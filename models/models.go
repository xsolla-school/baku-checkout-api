package models

import "time"

// Define your domain models here:
// - Item: ID (int), Name (string), Description (string), Price (int, in cents), Stock (int)
// - LineItem: ItemID (int), Quantity (int), Price (int)
// - Order: ID (int), UserID (int), Items ([]LineItem), Total (int), Status (string)

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	StockSize   int    `json:"stock_size"`
	Category    string `json:"category"`
}
type LineItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}
type Order struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
}
type CreateOrderRequest struct {
	UserID int        `json:"user_id"`
	Items  []LineItem `json:"items"`
}
type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
type Cart struct {
	ID           string     `json:"id"`
	UserID       int        `json:"user_id"`
	Items        []LineItem `json:"items"`
	LastActivity time.Time  `json:"last_activity"`
}
type CreateUserCartRequest struct {
	UserID int        `json:"user_id"`
	Items  []LineItem `json:"items"`
}
type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}
type CreateOrderFromCartRequest struct {
	UserID int `json:"user_id"`
}
type IdempotencyRecord struct {
	IdempotencyKey string                     `json:"idempotency_key"`
	Order          *Order                     `json:"order"`
	Request        CreateOrderFromCartRequest `json:"request"`
}
