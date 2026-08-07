package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	jwtvalidator "checkout-api/internal/jwt_validator"
	"checkout-api/internal/models"
	"checkout-api/internal/services"
)

type ItemService interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
}

type CartService interface {
	CreateCart(ctx context.Context, userID int, items []models.LineItem) (*models.Cart, error)
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, error)
	RemoveCartItem(ctx context.Context, userID int, itemID int) error
	GetCart(ctx context.Context, userID int) (*models.Cart, error)
}

type OrderService interface {
	CreateOrderFromCartWithIdempotency(ctx context.Context, userID int, idempotencyKey string) (*services.CreateOrderFromCartResult, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem) (*models.Order, services.PaymentResult, error)
}

type UserService interface {
	SignUp(ctx context.Context, email string, password string) (*models.User, error)
	Login(ctx context.Context, email string, password string) (*models.User, error)
}

type AuthService interface {
	IssueJWT(userID int) (string, error)
	CreateRefreshToken(ctx context.Context, userID int) (*models.RefreshToken, error)
	RotateRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	itemService       ItemService
	cartService       CartService
	orderService      OrderService
	userService       UserService
	authService       AuthService
	jwtValidator      *jwtvalidator.Validator
}

type HandlerDeps struct {
	ItemService      ItemService
	CartService      CartService
	OrderService     OrderService
	UserService      UserService
	AuthService      AuthService
	JWTSigningSecret string
}

// NewHandler creates a Handler with the given dependencies.
func NewHandler(deps HandlerDeps) *Handler {
	return &Handler{
		itemService:       deps.ItemService,
		cartService:       deps.CartService,
		orderService:      deps.OrderService,
		userService:       deps.UserService,
		authService:       deps.AuthService,
		jwtValidator:      jwtvalidator.New(deps.JWTSigningSecret),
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

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
