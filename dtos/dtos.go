package dtos

type CreateOrderRequest struct {
	UserId int `json:"user_id"`
}
type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}
type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type UserResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}
