package models

type CreateOrderRequest struct {
	UserID int        `json:"user_id"`
	Items  []LineItem `json:"line_items"`
}

type FilterRequest struct {
	Category string `json:"category"`
	Sort     string `json:"sort"`
}

type UpdateStockRequest struct {
	Stock int `json:"stock"`
}

type CreateCartRequest struct {
	UserID    int        `json:"user_id"`
	CartItems []CartItem `json:"items"`
}
