package dto

import "checkout-api/models"

type CreateOrderRequest struct {
	UserID int               `json:"user_id"`
	Items  []models.LineItem `json:"items"`
	Total  int               `json:"total"`
	Status string            `json:"status"`
}

type CartItemRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type CreateUserCartRequest struct {
	UserID int               `json:"user_id"`
	Items  []CartItemRequest `json:"items"`
}
