package handlers

import (
	"checkout-api/models"
	"checkout-api/store"
	"time"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error)
	RemoveCartItem(userID int, itemID int) (int, error)
	PlaceUserOrder(userID int) (*models.Order, int, error)
	GetUserOrders(userID int) ([]*models.Order, int, error)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(key string, statusCode int, body []byte)
	CreateUser(username, email, password string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
	SaveRefreshToken(userID int, token string, expiresAt time.Time) error
	GetRefreshToken(token string) (*store.RefreshTokenRecord, error)
	RevokeRefreshToken(token string) error
	GetUserCart(userID int) (*models.Cart, int, error)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}
