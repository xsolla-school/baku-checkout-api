package models

import "time"

type Order struct {
	ID         int        `json:"id"`
	UserID     int        `json:"user_id"`
	Items      []LineItem `json:"items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
	CreatedAt  time.Time  `json:"created_at"`
}

type Cart struct {
	UserID    int        `json:"user_id"`
	Items     []LineItem `json:"items"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type IdempotencyRecord struct {
	StatusCode   int
	ResponseBody []byte
	CreatedAt    time.Time
}
