package dto

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemId   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type UpdateQuantityRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type DeleteCartRequest struct {
	UserID int `json:"user_id"`
}

type CreatePlaceHolderRequest struct {
	UserID int `json:"user_id"`
}
type UpdateStockRequest struct {
	Stock int `json:"stock"`
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type ErrorMessageResponse struct {
	Message string `json:"message"`
}

type AuthResponse struct {
	JWT          string `json:"jwt"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}
