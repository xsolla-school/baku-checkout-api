package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"checkout-api/internal/models"
	"checkout-api/internal/services"
)

type ServiceStore interface {
	services.ItemStore
	services.CartStore
	services.OrderStore
	services.UserStore
	IdempotencyStore
}

type IdempotencyStore interface {
	GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	itemService      *services.ItemService
	cartService      *services.CartService
	orderService     *services.OrderService
	userService      *services.UserService
	idempotencyStore IdempotencyStore
}

// NewHandler creates a Handler with the given store-backed services.
func NewHandler(s ServiceStore) *Handler {
	return &Handler{
		itemService:      services.NewItemService(s),
		cartService:      services.NewCartService(s),
		orderService:     services.NewOrderService(s),
		userService:      services.NewUserService(s),
		idempotencyStore: s,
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

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
