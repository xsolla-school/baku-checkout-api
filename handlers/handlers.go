package handlers

import (
	"checkout-api/middleware"
	"checkout-api/models"
	"checkout-api/store"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(ctx context.Context, sort, category string) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) *models.Item
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, status string) (*models.Order, error)
	GetUserByUsername(ctx context.Context, email string) (*models.User, error)
	GetOrderHistory(ctx context.Context, userId int) []*models.Order
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	UpdateCartItem(ctx context.Context, userId int, itemId int, newQuantity int) (*models.Cart, error)
	DeleteCartItem(ctx context.Context, userID int, itemID int) error
	GetIdempotencyRecord(ctx context.Context, key string) (*store.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, key string, rec *store.IdempotencyRecord) error
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) (bool, error)
	CreateUser(ctx context.Context, req models.SignUpRequest) (*models.User, error)
	SaveRefreshToken(ctx context.Context, userID string, token string, expiresAt time.Time) error
	RotateRefreshToken(ctx context.Context, oldToken string, newToken string) (string, error)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}
type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}
type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (handler *Handler) CreateUserCartAndAddItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userIDStr, ok := request.Context().Value(middleware.UserIDKey).(string)
	if userIDStr == "" || !ok {
		http.Error(writer, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid user ID format", http.StatusBadRequest)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(writer, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := handler.itemStore.GetItem(request.Context(), item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		UserID: userID,
		Items:  orderItems,
	}

	err = handler.itemStore.CreateUserCart(request.Context(), userCart)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	updatedCart, err := handler.itemStore.GetUserCart(request.Context(), userID)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJson(writer, http.StatusCreated, updatedCart)
}

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	fmt.Print("get started")
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	// caching
	writer.Header().Set("Cache-Control", "public, max-age=3600")

	// query params for filtering  and  sorting

	sortBy := request.URL.Query().Get("sort")
	category := request.URL.Query().Get("category")

	items, _ := handler.itemStore.GetItems(request.Context(), category, sortBy)
	writeJson(writer, http.StatusOK, items)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return

	}
	item := handler.itemStore.GetItem(request.Context(), id)
	if item == nil {
		http.Error(writer, "item not found", http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	userIDStr, ok := request.Context().Value(middleware.UserIDKey).(string)
	if !ok || userIDStr == "" {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid user id in token", http.StatusBadRequest)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-key")
	if idempotencyKey == "" {
		http.Error(writer, "idempotency-key header is required", http.StatusBadRequest)
		return
	}
	bodyBytes, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	record, err := handler.itemStore.GetIdempotencyRecord(request.Context(), idempotencyKey)
	if err != nil {
		log.Println("Idempotency SQL error:", err) //
		http.Error(writer, "internal server error", http.StatusInternalServerError)
		return
	}

	if record != nil {
		if record.RequestBody != string(bodyBytes) {
			http.Error(writer, "idempotency-key payload conflict", http.StatusConflict)
			return
		}
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(record.StatusCode)
		writer.Write(record.ResponseBody)
		return
	}

	var req CreateOrderRequest
	//err := json.NewDecoder(request.Body).Decode(&req)
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	status := "paid"
	createdOrder, err := handler.itemStore.CreateOrder(request.Context(), userID, orderItems, status)

	var statusCode int
	var responseBytes []byte
	if err != nil {
		if errors.Is(err, store.ErrPaymentFailed) {
			statusCode = http.StatusPaymentRequired
			responseBytes, _ = json.Marshal(map[string]string{"error": err.Error()})
		} else {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		statusCode = http.StatusCreated
		responseBytes, _ = json.Marshal(createdOrder)
	}
	handler.itemStore.SaveIdempotencyRecord(request.Context(), idempotencyKey, &store.IdempotencyRecord{
		RequestBody:  string(bodyBytes),
		StatusCode:   statusCode,
		ResponseBody: responseBytes,
	})
	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(statusCode)
	writer.Write(responseBytes)

}

func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	trimmedPath := strings.Trim(request.URL.Path, "/")
	parts := strings.Split(trimmedPath, "/")

	if len(parts) != 3 || parts[0] != "users" || parts[2] != "orders" {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	idStr, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	orders := handler.itemStore.GetOrderHistory(request.Context(), idStr)
	writeJson(writer, http.StatusOK, orders)
}
func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr, ok := request.Context().Value(middleware.UserIDKey).(string)
	if userIDStr == "" || !ok {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart, err := handler.itemStore.GetUserCart(request.Context(), userID)
	if err != nil {
		log.Println(err)
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}
func (handler *Handler) UpdateCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemId, err := strconv.Atoi(path)
	if err != nil || itemId <= 0 {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}
	var req UpdateCartItemRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Quantity <= 0 {
		http.Error(writer, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}
	updatedCart, err := handler.itemStore.UpdateCartItem(request.Context(), req.UserID, itemId, req.Quantity)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	writeJson(writer, http.StatusOK, updatedCart)
}
func (handler *Handler) DeleteCartItem(writer http.ResponseWriter, request *http.Request) {

	userIDstr, ok := request.Context().Value(middleware.UserIDKey).(string) // Və ya int-dirsə (int)
	if !ok || userIDstr == "" {
		http.Error(writer, "unauthorized", http.StatusUnauthorized)
		return
	}
	userID, err := strconv.Atoi(userIDstr)

	path := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(path)
	if err != nil || itemID <= 0 {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}
	var req DeleteCartItemRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	err = handler.itemStore.DeleteCartItem(request.Context(), userID, itemID)

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}

func (handler *Handler) SignUp(writer http.ResponseWriter, request *http.Request) {
	fmt.Print("sign up started")
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	var req models.SignUpRequest
	err := json.NewDecoder(request.Body).Decode(&req)

	if err != nil {
		http.Error(writer, "Invalid request", http.StatusBadRequest)
		return
	}
	user, err := handler.itemStore.CreateUser(request.Context(), req)
	if err != nil {
		http.Error(writer, "Invalid request", http.StatusBadRequest)
		return
	}
	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	json.NewEncoder(writer).Encode(user)
}
func (handler *Handler) Login(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.SignUpRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.GetUserByUsername(request.Context(), req.Username)
	if err != nil || user == nil {
		http.Error(writer, "invalid username or password", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password))
	if err != nil {
		http.Error(writer, "invalid username or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := GenerateAccessToken(user.ID)
	if err != nil {
		http.Error(writer, "failed to generate access token", http.StatusInternalServerError)
		return
	}

	refreshToken, err := GenerateRefreshToken()
	if err != nil {
		http.Error(writer, "failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	expiresAt := time.Now().Add(7 * 24 * time.Hour)
	err = handler.itemStore.SaveRefreshToken(request.Context(), user.ID, refreshToken, expiresAt)
	if err != nil {
		http.Error(writer, "failed to store refresh token", http.StatusInternalServerError)
		return
	}

	log.Println(" Successfull login")
	writeJson(writer, http.StatusOK, map[string]interface{}{
		"user_id":       user.ID,
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}
func GenerateAccessToken(userID string) (string, error) {
	claims := jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "my-secret-key"
	}
	return token.SignedString([]byte(secret))
}

func (handler *Handler) RefreshToken(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet && request.Method != http.MethodPost {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	oldRefreshToken := request.Header.Get("X-Refresh-Token")
	if oldRefreshToken == "" {
		oldRefreshToken = request.URL.Query().Get("refresh_token")
	}

	if oldRefreshToken == "" {
		http.Error(writer, "refresh token is required", http.StatusBadRequest)
		return
	}

	newRefreshToken, err := GenerateRefreshToken()
	if err != nil {
		http.Error(writer, "failed to generate refresh token", http.StatusInternalServerError)
		return
	}

	userID, err := handler.itemStore.RotateRefreshToken(request.Context(), oldRefreshToken, newRefreshToken)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusUnauthorized)
		return
	}

	newAccessToken, err := GenerateAccessToken(userID)
	if err != nil {
		http.Error(writer, "failed to generate access token", http.StatusInternalServerError)
		return
	}

	writeJson(writer, http.StatusOK, map[string]interface{}{
		"access_token":  newAccessToken,
		"refresh_token": newRefreshToken,
	})
}
func GenerateRefreshToken() (string, error) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
