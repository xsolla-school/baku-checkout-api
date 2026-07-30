package models

import "time"

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Category    string `json:"category"`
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

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Cart struct {
	ID         string     `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"items"`
	AccessedAt time.Time  `json:"-"` //? hides json from API responses
}

type IdempotencyRecord struct {
	StatusCode  int
	RequestBody []byte
	Data        map[string]string
	ExpiresAt   time.Time
}
