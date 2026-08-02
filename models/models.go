package models

import "time"

// Define your domain models here:
// - Item: ID (int), Name (string), Description (string), Price (int, in cents), Stock (int)
// - LineItem: ItemID (int), Quantity (int), Price (int)
// - Order: ID (int), UserID (int), Items ([]LineItem), Total (int), Status (string)

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	StockSize   int    `json:"stock_size"`
}
type LineItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}
type Order struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"line_items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
}

type Cart struct {
	ID        string     `json:"id"`
	UserID    int        `json:"user_id"`
	Items     []LineItem `json:"items"`
	Total     int        `json:"total"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type IdempotencyKey struct {
	Key    string    `json:"key"`
	Status string    `json:"status"`
	Header string    `json:"header"`
	Body   *Cart     `json:"body"`
	Time   time.Time `json:"time"`
}
