package handlers

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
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
	CreateUser(ctx context.Context, email string, hash []byte) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
}

type TokenIssuer interface {
	Issue(userID int) (string, error)
	Parse(raw string) (int, error)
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

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, statusCode int, message string) {
	writeJSON(w, statusCode, ErrorMessageResponse{Message: message})
}

func userIDFromHeader(r *http.Request) (int, error) {
	value := r.Header.Get("X-User-ID")
	if value == "" {
		return 0, errors.New("missing X-User-ID header")
	}

	userID, err := strconv.Atoi(value)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid X-User-ID header")
	}

	return userID, nil
}
