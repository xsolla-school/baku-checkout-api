package handlers

import (
	"checkout-api/models"
	"checkout-api/store"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	ClaimIdempotencyKey(ctx context.Context, key string, requestHash string) (bool, *store.IdempotencyRecord, error)
	CompleteIdempotencyKey(ctx context.Context, key string, responseBody []byte, statusCode int) error
	CreateUser(ctx context.Context, username string, passwordHash string) (*store.User, error)
	GetUserByUsername(ctx context.Context, username string) (*store.User, error)
	StoreRefreshToken(ctx context.Context, userID int, token string, expiresAt time.Time) error
	GetRefreshToken(ctx context.Context, token string) (*store.RefreshToken, error)
	DeactivateRefreshToken(ctx context.Context, token string) error
}

type Handler struct {
	store ItemStore
}

func NewHandler(s ItemStore) *Handler {
	return &Handler{
		store: s,
	}
}

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}
type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type AddItemToCartRequest struct {
	Items []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type CreateOrderFromCartRequest struct {
	UserID int `json:"user_id"`
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}
type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) RefreshTokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	oldToken := r.Header.Get("X-Refresh-Token")
	if oldToken == "" {
		http.Error(w, "missing X-Refresh-Token header", http.StatusBadRequest)
		return
	}

	rt, err := h.store.GetRefreshToken(r.Context(), oldToken)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetRefreshToken: %s", err), http.StatusInternalServerError)
		return
	}
	if rt == nil {
		http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	if err := h.store.DeactivateRefreshToken(r.Context(), oldToken); err != nil {
		http.Error(w, fmt.Sprintf("Error on DeactivateRefreshToken: %s", err), http.StatusInternalServerError)
		return
	}

	accessToken, err := GenerateJWT(rt.UserID, 15*time.Minute)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating access token: %s", err), http.StatusInternalServerError)
		return
	}

	newRefreshToken, err := GenerateRefreshToken()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating refresh token: %s", err), http.StatusInternalServerError)
		return
	}

	refreshExpiry := time.Now().Add(30 * 24 * time.Hour)
	if err := h.store.StoreRefreshToken(r.Context(), rt.UserID, newRefreshToken, refreshExpiry); err != nil {
		http.Error(w, fmt.Sprintf("Error storing refresh token: %s", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": newRefreshToken,
	})
}
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.store.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserByUsername: %s", err), http.StatusInternalServerError)
		return
	}
	if user == nil {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid username or password", http.StatusUnauthorized)
		return
	}

	accessToken, err := GenerateJWT(user.ID, 15*time.Minute)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating access token: %s", err), http.StatusInternalServerError)
		return
	}

	refreshToken, err := GenerateRefreshToken()
	if err != nil {
		http.Error(w, fmt.Sprintf("Error generating refresh token: %s", err), http.StatusInternalServerError)
		return
	}

	refreshExpiry := time.Now().Add(30 * 24 * time.Hour)
	if err := h.store.StoreRefreshToken(r.Context(), user.ID, refreshToken, refreshExpiry); err != nil {
		http.Error(w, fmt.Sprintf("Error storing refresh token: %s", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{
		"access_token":  accessToken,
		"refresh_token": refreshToken,
	})
}
func mockProcessPayment(amount int) PaymentResult {
	if amount > 0 && amount < 1000000 {
		return PaymentResult{
			Success:       true,
			TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
		}
	}
	return PaymentResult{
		Success: false,
		Error:   "Payment declined",
	}
}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(req.Username) == "" {
		http.Error(w, "username is required", http.StatusBadRequest)
		return
	}
	if len(req.Password) < 8 {
		http.Error(w, "password must be at least 8 characters", http.StatusBadRequest)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, "failed to process password", http.StatusInternalServerError)
		return
	}

	user, err := h.store.CreateUser(r.Context(), req.Username, string(passwordHash))
	if err != nil {
		if errors.Is(err, store.ErrUsernameTaken) {
			http.Error(w, "username already taken", http.StatusConflict)
			return
		}
		http.Error(w, fmt.Sprintf("Error on CreateUser: %s", err), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{
		"id":       user.ID,
		"username": user.Username,
	})
}
func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	existing, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserCart query: %s", err), http.StatusInternalServerError)
		return
	}
	if existing != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	cartItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error on GetItem query: %s", err), http.StatusInternalServerError)
			return
		}
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		cartItems = append(cartItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		UserID: req.UserID,
		Items:  cartItems,
	}

	if err := h.store.CreateUserCart(r.Context(), userCart); err != nil {
		http.Error(w, fmt.Sprintf("Error on CreateUserCart: %s", err), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, userCart)
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	updated, err := h.store.UpdateCartItem(r.Context(), req.UserID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on UpdateCartItem: %s", err), http.StatusInternalServerError)
		return
	}
	if !updated {
		writeJSON(w, http.StatusOK, map[string]string{"message": "item not found in cart or cart does not exist for this user"})
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserCart: %s", err), http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	removed, err := h.store.RemoveCartItem(r.Context(), userID, itemID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on RemoveCartItem: %s", err), http.StatusInternalServerError)
		return
	}
	if !removed {
		writeJSON(w, http.StatusOK, "item not found in cart or cart does not exist for this user")
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserCart: %s", err), http.StatusInternalServerError)
		return
	}
	if cart != nil && len(cart.Items) == 0 {
		if err := h.store.DeleteUserCart(r.Context(), userID); err != nil {
			http.Error(w, fmt.Sprintf("Error on DeleteUserCart: %s", err), http.StatusInternalServerError)
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserCart: %s", err), http.StatusInternalServerError)
		return
	}
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJSON(w, http.StatusOK, emptyCart)
		return
	}

	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) CreateOrderFromCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	var req CreateOrderFromCartRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	hash := sha256.Sum256(bodyBytes)
	requestHash := hex.EncodeToString(hash[:])

	claimed, existing, err := h.store.ClaimIdempotencyKey(r.Context(), idempotencyKey, requestHash)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on ClaimIdempotencyKey: %s", err), http.StatusInternalServerError)
		return
	}

	if !claimed {
		if existing.RequestHash != requestHash {
			http.Error(w, "Idempotency-Key already used with a different request body", http.StatusUnprocessableEntity)
			return
		}
		if existing.Status == "completed" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(existing.StatusCode)
			w.Write(existing.ResponseBody)
			return
		}
		http.Error(w, "request with this Idempotency-Key is already being processed", http.StatusConflict)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetUserCart: %s", err), http.StatusInternalServerError)
		return
	}
	if cart == nil {
		writeJSON(w, http.StatusOK, map[string]string{"message": "no cart exists for this user"})
		return
	}

	if len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}

	total := 0
	for _, item := range cart.Items {
		total += item.Price * item.Quantity
	}

	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, err := h.store.CreateOrder(r.Context(), req.UserID, cart.Items, total, status)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on CreateOrder: %s", err), http.StatusInternalServerError)
		return
	}
	if paymentResult.Success {
		if err := h.store.DeleteUserCart(r.Context(), req.UserID); err != nil {
			http.Error(w, fmt.Sprintf("Error on DeleteUserCart: %s", err), http.StatusInternalServerError)
			return
		}
	}

	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}
	responseBody, _ := json.Marshal(responseData)

	statusCode := http.StatusCreated
	if !paymentResult.Success {
		statusCode = http.StatusPaymentRequired
	}

	if err := h.store.CompleteIdempotencyKey(r.Context(), idempotencyKey, responseBody, statusCode); err != nil {
		http.Error(w, fmt.Sprintf("Error on CompleteIdempotencyKey: %s", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items, err := h.store.GetItems(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, nil)
		return
	}

	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item, err := h.store.GetItem(r.Context(), id)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on GetItem query: %s", err), http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "failed to read request body", http.StatusBadRequest)
		return
	}

	var req CreateOrderRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "Order must contain at least one item", http.StatusBadRequest)
		return
	}

	hash := sha256.Sum256(bodyBytes)
	requestHash := hex.EncodeToString(hash[:])

	claimed, existing, err := h.store.ClaimIdempotencyKey(r.Context(), idempotencyKey, requestHash)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on ClaimIdempotencyKey: %s", err), http.StatusInternalServerError)
		return
	}

	if !claimed {
		if existing.RequestHash != requestHash {
			http.Error(w, "Idempotency-Key already used with a different request body", http.StatusUnprocessableEntity)
			return
		}
		if existing.Status == "completed" {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(existing.StatusCode)
			w.Write(existing.ResponseBody)
			return
		}
		// status == "processing": another request with this key is still in flight.
		http.Error(w, "request with this Idempotency-Key is already being processed", http.StatusConflict)
		return
	}

	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			http.Error(w, fmt.Sprintf("Error on GetItem query: %s", err), http.StatusInternalServerError)
			return
		}
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		itemTotal := storeItem.Price * item.Quantity
		total += itemTotal
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	userID, ok := UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	order, err := h.store.CreateOrder(r.Context(), userID, orderItems, total, status)
	if err != nil {
		http.Error(w, fmt.Sprintf("Error on processing order: %s", err), http.StatusInternalServerError)
		return
	}

	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}
	responseBody, _ := json.Marshal(responseData)

	statusCode := http.StatusCreated
	if !paymentResult.Success {
		statusCode = http.StatusPaymentRequired
	}

	if err := h.store.CompleteIdempotencyKey(r.Context(), idempotencyKey, responseBody, statusCode); err != nil {
		http.Error(w, fmt.Sprintf("Error on CompleteIdempotencyKey: %s", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
