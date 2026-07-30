package dto

type UpdateQuantityRequest struct {
	UserId   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
