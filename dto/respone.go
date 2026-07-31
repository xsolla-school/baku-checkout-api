package dto

import (
	"checkout-api/models"
	"time"
)

type PaymentResponse struct {
	UserId     int                `json:"user_id"`
	Items      []*models.LineItem `json:"items"`
	TotalPrice int                `json:"total_price"`
	Status     string             `json:"status"`
	CreatedAt  time.Time          `json:"created_at"`
}
