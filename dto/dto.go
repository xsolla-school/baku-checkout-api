package dto

import "checkout-api/models"

type CreateOrderRequest struct {
	UserID int               `json:"user_id"`
	Items  []models.LineItem `json:"items"`
	Total  int               `json:"total"`
	Status string            `json:"status"`
}
