package dtos

type CreateOrderRequest struct {
	UserId int `json:"user_id"`
}
type CartItemRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type CreateUserCartRequest struct {
	UserID int               `json:"user_id"`
	Items  []CartItemRequest `json:"items"`
}
type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}
type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type SignupRequest struct {
	Username  string `json:"username"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}
type UserResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}
