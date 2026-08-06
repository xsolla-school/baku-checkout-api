package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	jwtvalidator "checkout-api/internal/jwt_validator"
	"checkout-api/internal/models"
	"checkout-api/internal/services"

	"github.com/golang-jwt/jwt/v5"
)

type ServiceStore interface {
	services.ItemStore
	services.CartStore
	services.OrderStore
	services.UserStore
	IdempotencyStore
	RefreshTokenStore
}

type IdempotencyStore interface {
	GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, key string, record *models.IdempotencyRecord) error
}

type RefreshTokenStore interface {
	SaveRefreshToken(ctx context.Context, token *models.RefreshToken) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	DeactivateRefreshToken(ctx context.Context, token string) error
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	itemService       *services.ItemService
	cartService       *services.CartService
	orderService      *services.OrderService
	userService       *services.UserService
	idempotencyStore  IdempotencyStore
	refreshTokenStore RefreshTokenStore
	jwtSigningSecret  string
	jwtValidator      *jwtvalidator.Validator
}

// NewHandler creates a Handler with the given store-backed services.
func NewHandler(s ServiceStore, jwtSigningSecret string) *Handler {
	return &Handler{
		itemService:       services.NewItemService(s),
		cartService:       services.NewCartService(s),
		orderService:      services.NewOrderService(s),
		userService:       services.NewUserService(s),
		idempotencyStore:  s,
		refreshTokenStore: s,
		jwtSigningSecret:  jwtSigningSecret,
		jwtValidator:      jwtvalidator.New(jwtSigningSecret),
	}
}

type ItemQuantityRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

// CreateOrderRequest is the payload for POST /orders.
type CreateOrderRequest struct {
	Items []ItemQuantityRequest `json:"items"`
}

type CreateUserCartRequest struct {
	Items []ItemQuantityRequest `json:"items"`
}

type AddItemToCartRequest struct {
	Items []ItemQuantityRequest `json:"items"`
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity"`
}

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Token        string       `json:"token"`
	RefreshToken string       `json:"refresh_token"`
	User         *models.User `json:"user"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type contextKey string

const userIDContextKey contextKey = "user_id"

func (h *Handler) parseUserIDFromRequest(r *http.Request) (int, error) {
	return h.jwtValidator.UserIDFromAuthorizationHeader(r.Header.Get("Authorization"))
}

func userIDFromContext(ctx context.Context) (int, error) {
	userID, ok := ctx.Value(userIDContextKey).(int)
	if !ok {
		return 0, errors.New("missing user id in context")
	}

	return userID, nil
}

func (h *Handler) AuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		userID, err := h.parseUserIDFromRequest(r)
		if err != nil {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDContextKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (h *Handler) issueJWT(userID int) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})

	return token.SignedString([]byte(h.jwtSigningSecret))
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
