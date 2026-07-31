package models

import "time"

// info for all items
// struct is for keeping different informations in one place
type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	StockSize   int    `json:"stock_size"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Category    string `json:"category"`
}

// info for the items that are in cart
type LineItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}

// represents all orders and its infos
type Order struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"line_items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
}
type CartItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type Cart struct {
	UserID    int        `json:"user_id"`
	Items     []CartItem `json:"items"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type IdempotencyRecord struct {
	Key          string // eyni sorgu gonderilmesin deye idempotency key
	RequestHash  string
	StatusCode   int // sorgunun neticesi
	ResponseBody []byte
	CreatedAt    time.Time
}
