package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"checkout-api/internal/services"
)

type ServiceStore interface {
	services.ItemStore
	services.CartStore
	services.OrderStore
	services.UserStore
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	itemService      *services.ItemService
	cartService      *services.CartService
	orderService     *services.OrderService
	userService      *services.UserService
	idempotencyCache map[string]*IdempotencyRecord
}

// NewHandler creates a Handler with the given store-backed services.
func NewHandler(s ServiceStore) *Handler {
	return &Handler{
		itemService:      services.NewItemService(s),
		cartService:      services.NewCartService(s),
		orderService:     services.NewOrderService(s),
		userService:      services.NewUserService(s),
		idempotencyCache: make(map[string]*IdempotencyRecord),
	}
}

type ItemQuantityRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

// CreateOrderRequest is the payload for POST /orders.
type CreateOrderRequest struct {
	UserID int                   `json:"user_id"`
	Items  []ItemQuantityRequest `json:"items"`
}

type CreateUserCartRequest struct {
	UserID int                   `json:"user_id"`
	Items  []ItemQuantityRequest `json:"items"`
}

type AddItemToCartRequest struct {
	Items []ItemQuantityRequest `json:"items"`
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type RemoveCartItemRequest struct {
	UserID int `json:"user_id"`
}

type GetUserCartRequest struct {
	UserID int `json:"user_id"`
}

type CreateOrderFromCartRequest struct {
	UserID int `json:"user_id"`
}

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type IdempotencyRecord struct {
	Response   []byte
	StatusCode int
	Expiry     time.Time
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
