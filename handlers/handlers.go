package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"checkout-api/models"
	"checkout-api/store"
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
	CreateUser(ctx context.Context, username string, password string) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store            ItemStore
	mu               sync.Mutex
	idempotencyCache map[string]*IdempotencyRecord
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore) *Handler {
	return &Handler{
		store:            s,
		idempotencyCache: make(map[string]*IdempotencyRecord),
	}
}

// CreateOrderRequest is the payload for POST /orders.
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

type SignInRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type IdempotencyRecord struct {
	Response   []byte
	StatusCode int
	Expiry     time.Time
}

// PaymentResult represents a response from the payment provider.
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

// mockProcessPayment simulates a payment provider call.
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

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	existingCart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cart")
		return
	}
	if existingCart != nil {
		writeError(w, http.StatusConflict, "cart already exists")
		return
	}

	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, "can't create empty cart")
		return
	}

	quantities := make(map[int]int)
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "quantity must be greater than 0")
			return
		}
		quantities[item.ItemID] += item.Quantity
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	seen := make(map[int]bool)
	for _, item := range req.Items {
		if seen[item.ItemID] {
			continue
		}
		seen[item.ItemID] = true
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil || storeItem == nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Item %d not found", item.ItemID))
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: quantities[item.ItemID],
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: req.UserID,
		Items:  orderItems,
	}

	if err := h.store.CreateUserCart(r.Context(), userCart); err != nil {
		if errors.Is(err, store.ErrCartExists) {
			writeError(w, http.StatusConflict, "cart already exists")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create cart")
		return
	}
	writeJSON(w, http.StatusCreated, userCart)

}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, "quantity must be greater than 0")
		return
	}

	updated, err := h.store.UpdateCartItem(r.Context(), req.UserID, itemID, req.Quantity)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to update cart item")
		return
	}
	if !updated {
		writeError(w, http.StatusNotFound, "item not found in cart or cart does not exist for this user")
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cart")
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		writeError(w, http.StatusBadRequest, "invalid path")
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	removed, err := h.store.RemoveCartItem(r.Context(), req.UserID, itemID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove cart item")
		return
	}
	if !removed {
		writeError(w, http.StatusNotFound, "item not found in cart or cart does not exist for this user")
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cart")
		return
	}
	if cart != nil && len(cart.Items) == 0 {
		if err := h.store.DeleteUserCart(r.Context(), req.UserID); err != nil {
			writeError(w, http.StatusInternalServerError, "failed to delete cart")
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		writeError(w, http.StatusBadRequest, "missing X-User-ID header")
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid X-User-ID header")
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cart")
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
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeError(w, http.StatusBadRequest, "Idempotency-Key header is required")
		return
	}

	var req CreateOrderFromCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	cacheKey := fmt.Sprintf("%d:%s", req.UserID, idempotencyKey)
	h.mu.Lock()
	record, exists := h.idempotencyCache[cacheKey]
	if exists && time.Now().Before(record.Expiry) {
		h.mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.StatusCode)
		w.Write(record.Response)
		return
	}
	if exists {
		delete(h.idempotencyCache, cacheKey)
	}
	h.mu.Unlock()

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get cart")
		return
	}
	if cart == nil {
		writeError(w, http.StatusNotFound, "no cart exists for this user")
		return
	}

	if len(cart.Items) == 0 {
		writeError(w, http.StatusBadRequest, "cart is empty")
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
		if errors.Is(err, store.ErrItemNotFound) {
			writeError(w, http.StatusNotFound, "item not found")
			return
		}
		if errors.Is(err, store.ErrInsufficientStock) {
			writeError(w, http.StatusConflict, "insufficient stock")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	if paymentResult.Success {
		if err := h.store.DeleteUserCart(r.Context(), req.UserID); err != nil {
			fmt.Printf("failed to delete cart for user %d: %v\n", req.UserID, err)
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

	if paymentResult.Success {
		h.mu.Lock()
		h.idempotencyCache[cacheKey] = &IdempotencyRecord{
			Response:   responseBody,
			StatusCode: statusCode,
			Expiry:     time.Now().Add(24 * time.Hour),
		}
		h.mu.Unlock()
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

// SignUp handles POST /signup — creates a new user.
func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "username and password are required")
		return
	}

	existing, err := h.store.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check username")
		return
	}
	if existing != nil {
		writeError(w, http.StatusConflict, "username already taken")
		return
	}

	user, err := h.store.CreateUser(r.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, store.ErrUsernameTaken) {
			writeError(w, http.StatusConflict, "username already taken")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create user")
		return
	}

	writeJSON(w, http.StatusCreated, user)
}

// SignIn handles POST /signin — verifies credentials.
func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req SignInRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	user, err := h.store.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check username")
		return
	}
	if user == nil || user.Password != req.Password {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"message": "invalid credentials"})
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"message": "login successful",
		"user":    user,
	})
}

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	items, err := h.store.GetItems(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to get items")
		return
	}

	// return  200 to client
	writeJSON(w, http.StatusOK, items)
	// return
}

// GetItemByID handles GET /items/{id} — returns a single item.
func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item ID")
		return
	}

	item, err := h.store.GetItem(r.Context(), id)
	if err != nil || item == nil {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}

	writeJSON(w, http.StatusOK, item)
}

// CreateOrder handles POST /orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Validate and calculate total
	total := 0
	quantities := make(map[int]int)
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			writeError(w, http.StatusBadRequest, "quantity must be greater than 0")
			return
		}
		quantities[item.ItemID] += item.Quantity
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	seen := make(map[int]bool)
	for _, item := range req.Items {
		if seen[item.ItemID] {
			continue
		}
		seen[item.ItemID] = true
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil || storeItem == nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("Item %d not found", item.ItemID))
			return
		}
		itemTotal := storeItem.Price * quantities[item.ItemID]
		total += itemTotal
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: quantities[item.ItemID],
			Price:    storeItem.Price,
		})
	}

	// Process payment (mock)
	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, err := h.store.CreateOrder(r.Context(), req.UserID, orderItems, total, status)
	if err != nil {
		if errors.Is(err, store.ErrItemNotFound) {
			writeError(w, http.StatusNotFound, "item not found")
			return
		}
		if errors.Is(err, store.ErrInsufficientStock) {
			writeError(w, http.StatusConflict, "insufficient stock")
			return
		}
		writeError(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	if paymentResult.Success {
		writeJSON(w, http.StatusCreated, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	} else {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	}
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// writeError writes a JSON error response.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
