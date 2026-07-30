package models

type CreatedCartResponse struct {
	UserID    int        `json:"user_id"`
	CartItems []CartItem `json:"items"`
}

type CreatedCartItemResponse struct {
	ItemID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type GetCartResponse struct {
	UserID    int        `json:"user_id"`
	CartItems []CartItem `json:"items"`
}
