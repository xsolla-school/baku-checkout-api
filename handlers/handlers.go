package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"checkout-api/auth"
	"checkout-api/models"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, totalPrice int, status string) (*models.Order, error)
	GetOrderHistory(ctx context.Context, userID int) ([]*models.Order, error)
	CreateCart(ctx context.Context, cart *models.Cart) (*models.Cart, error)
	GetCart(ctx context.Context, userID int) (*models.Cart, error)
	UpdateCartItem(ctx context.Context, userID, itemID, quantity int) (*models.Cart, error)
	DeleteCartItem(ctx context.Context, userID, itemID int) error
	DeleteCart(ctx context.Context, userID int) error
	GetIdempotentOrder(ctx context.Context, userID int, key string) (*models.Order, bool, error)
	SaveIdempotentOrder(ctx context.Context, userID int, key string, order *models.Order) error
	CreateUser(ctx context.Context, email string, hash []byte) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateRefreshToken(ctx context.Context, userID int, hash []byte, expiresAt time.Time) error
	RotateRefreshToken(ctx context.Context, oldHash, newHash []byte, expiresAt time.Time) (int, error)
}

type TokenIssuer interface {
	Issue(userID int) (string, error)
	Parse(raw string) (int, error)
	IssueRefresh() (auth.RefreshToken, error)
	HashRefresh(token string) []byte
}

type Handler struct {
	itemStore ItemStore
	tokens    TokenIssuer
}

func NewHandler(itemStore ItemStore, tokens TokenIssuer) *Handler {
	return &Handler{
		itemStore: itemStore,
		tokens:    tokens,
	}
}

type Validator interface {
	Validate() error
}

func decodeJSON[T Validator](w http.ResponseWriter, r *http.Request) (T, bool) {
	var request T

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return request, false
	}

	if err := request.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return request, false
	}

	return request, true
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorMessageResponse{Message: message})
}
