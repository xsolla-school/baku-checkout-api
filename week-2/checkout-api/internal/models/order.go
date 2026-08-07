package models

type Order struct {
	ID     int        `json:"id"`
	UserID int        `json:"user_id"`
	Items  []LineItem `json:"items"`
	Total  int        `json:"total"`
	Status string     `json:"status"`
}
