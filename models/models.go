package models

import "time"

type Item struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
	CreatedAt   string `json:"created_at"`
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
	CreatedAt  time.Time  `json:"created_at"`
}

type OrderItem struct {
	OrderID  int `json:"order_id"`
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}

type User struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type CartItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type Cart struct {
	ID             int        `json:"id"`
	UserID         int        `json:"user_id"`
	CartItems      []CartItem `json:"items"`
	LastActivityAt time.Time  `json:"-"`
}

type IdempotencyRecord struct {
	Key        string
	StatusCode int
	Body       []byte
	CreatedAt  time.Time
}

type FilterRequest struct {
	Category string `json:"category"`
	Sort     string `json:"sort"`
}

type UpdateStockRequest struct {
	Stock int `json:"stock"`
}
