package dto

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	
	Items []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	}
}
