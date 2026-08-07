package transport

import (
	"checkout-api/internal/models"
	"checkout-api/internal/services"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) *models.Item
	GetOrdersByUserID(ctx context.Context, userID int) []*models.Order
	GetUserCart(ctx context.Context, userID int) *models.Cart
	UpdateCartItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error)
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	GetIdempotencyRecord(ctx context.Context, key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord)
	ReserveIdempotencyKey(ctx context.Context, key string) bool
	CreateUser(ctx context.Context, email, password string) error
	FindUserByEmail(ctx context.Context, email string) (*models.User, error)
	SaveRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store       ItemStore
	service     *services.OrderService
	cartService *services.CartService
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore, svc *services.OrderService, cartSvc *services.CartService) *Handler {
	return &Handler{store: s, service: svc, cartService: cartSvc}
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		fmt.Printf("Failed to encode json response: %v\n", err)
	}
}

// WithTimeout is a middleware that cancels the request context after a given duration.
func WithTimeout(timeout time.Duration, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Create the timed context
		ctx, cancel := context.WithTimeout(r.Context(), timeout)
		defer cancel() // Automatically clean up resources when the request finishes

		// Replace the original request with a new one that contains the timed context
		rWithTimedCtx := r.WithContext(ctx)

		// Call the next handler in the chain
		next(w, rWithTimedCtx)
	}
}
