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
	Items      []LineItem `json:"line_items"`
	TotalPrice int        `json:"total_price"`
	Status     string     `json:"status"`
}

type Cart struct {
	ID        int        `json:"id"`
	UserID    int        `json:"user_id"`
	Items     []LineItem `json:"line_items"`
	UpdatedAt time.Time  `json:"updated_at"`
}

type IdempotencyRecord struct {
	Key          string        `json:"key"`
	RequestBody  []byte        `json:"request"`
	StatusCode   int           `json:"status_code"`
	ContentType  string        `json:"content_type"`
	ResponseBody []byte        `json:"response"`
	CreatedAt    time.Time     `json:"created_at"`
	Completed    bool          `json:"-"`
	Finished     chan struct{} `json:"-"`
}

type User struct {
	ID           int       `json:"id"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	CreatedAt    time.Time `json:"created_at"`
}

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type RefreshToken struct {
	Token     string    `json:"token"`
	UserID    int       `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	Revoked   bool      `json:"revoked"`
}

const (
	IdempotencyReserved   = "reserved"
	IdempotencyCached     = "cached"
	IdempotencyConflict   = "conflict"
	IdempotencyProcessing = "processing"
)
