package models

import "time"

// Define your domain models here:
// - Item: ID (int), Name (string), Description (string), Price (int, in cents), Stock (int)
// - LineItem: ItemID (int), Quantity (int), Price (int)
// - Order: ID (int), UserID (int), Items ([]LineItem), Total (int), Status (string)

type Item struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int       `json:"price"`
	StockSize   int       `json:"stock_size"`
	Category    string    `json:"category"`
	CreatedAt   time.Time `json:"created_at"`
}
type LineItem struct {
	ItemID   int    `json:"item_id"`
	Quantity int    `json:"quantity"`
	Price    int    `json:"price"`
	Category string `json:"category"`
}
type Order struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
}
type Cart struct {
	ID           string     `json:"id"`
	UserID       int        `json:"user_id"`
	Items        []LineItem `json:"items"`
	LastActivity time.Time  `json:"-"`
}
type User struct {
	ID        string    `json:"id"`
	Username  string    `json:"username"`
	Password  string    `json:"-"`
	CreatedAt time.Time `json:"created_at"`
}
type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
