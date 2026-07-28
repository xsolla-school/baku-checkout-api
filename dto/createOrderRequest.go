package dto

type CreateOrderItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type CreateOrderRequest struct {
	UserID int               `json:"user_id"`
	Items  []CreateOrderItem `json:"items"`
}
