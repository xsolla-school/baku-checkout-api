package handlers

import (
	"checkout-api/store"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"checkout-api/models"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	CreateUser(ctx context.Context, username string, password string) (*models.User, error)
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, idempotencyKey string, userID int, items []models.LineItem, total int, status string) (order *models.Order, existed bool, err error)
	CreateUserCart(ctx context.Context, cart *models.Cart) error
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) error
	RemoveCartItem(ctx context.Context, userID int, itemID int) error
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store            ItemStore
	redis            *store.RedisStore
	idempotencyCache map[string]*IdempotencyRecord
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore, redis *store.RedisStore) *Handler {
	return &Handler{
		store:            s,
		redis:            redis,
		idempotencyCache: make(map[string]*IdempotencyRecord),
	}
}

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type SignUpResponse struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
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

type RedisCreateItemRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Price       int    `json:"price"`
	Stock       int    `json:"stock"`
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

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	var req SignUpRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("username and password are required"))
		return
	}

	user, err := h.store.CreateUser(r.Context(), req.Username, req.Password)
	if err != nil {
		if errors.Is(err, store.ErrUsernameTaken) {
			writeError(w, http.StatusConflict, err)
			return
		}
		log.Printf("error creating user: %v", err)
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	res := SignUpResponse{
		ID:       user.ID,
		Username: user.Username,
	}

	writeJSON(w, http.StatusCreated, res)
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err)
	}
	if cart != nil && len(cart.Items) > 0 {
		writeError(w, http.StatusConflict, fmt.Errorf("cart already exists"))
		return
	}

	if len(req.Items) == 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("can't create empty cart"))
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			writeError(w, http.StatusNotFound, fmt.Errorf("item not found"))
			return
		}
		if storeItem == nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("item %d not found", item.ItemID))
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		UserID: req.UserID,
		Items:  orderItems,
	}

	err = h.store.CreateUserCart(r.Context(), userCart)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("error creating user cart"))
	}

	writeJSON(w, http.StatusCreated, userCart)
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid item ID"))
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if req.Quantity <= 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("quantity must be greater than 0"))
		return
	}

	if err := h.store.UpdateCartItem(r.Context(), req.UserID, itemID, req.Quantity); err != nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("item not found in cart or cart does not exist for this user"))
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to get user cart"))
		return
	}
	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid item ID"))
		return
	}

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	if err = h.store.RemoveCartItem(r.Context(), req.UserID, itemID); err != nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("item not found in cart or cart does not exist for this user"))
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to get user cart"))
		return
	}
	if cart != nil && len(cart.Items) == 0 {
		if err = h.store.DeleteUserCart(r.Context(), req.UserID); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to delete user cart"))
			return
		}
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("missing X-User-ID header"))
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid X-User-ID header"))
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if cart == nil || len(cart.Items) == 0 {
		emptyCart := &models.Cart{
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
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("Idempotency-Key header is required"))
		return
	}

	if record, exists := h.idempotencyCache[idempotencyKey]; exists {
		if time.Now().Before(record.Expiry) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.StatusCode)
			w.Write(record.Response)
			return
		}
		delete(h.idempotencyCache, idempotencyKey)
	}

	var req CreateOrderFromCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to get user cart"))
		return
	}
	if cart == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("no cart exists for this user"))
		return
	}

	if len(cart.Items) == 0 {
		writeError(w, http.StatusBadRequest, fmt.Errorf("cart is empty"))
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

	order, existed, err := h.store.CreateOrder(r.Context(), idempotencyKey, req.UserID, cart.Items, total, status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to create order"))
		return
	}

	if paymentResult.Success && !existed {
		if err = h.store.DeleteUserCart(r.Context(), req.UserID); err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to delete user cart"))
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

	h.idempotencyCache[idempotencyKey] = &IdempotencyRecord{
		Response:   responseBody,
		StatusCode: statusCode,
		Expiry:     time.Now().Add(24 * time.Hour),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	items, err := h.store.GetItems(r.Context())
	if err != nil {
		// return 500 to the client
		writeJSON(w, http.StatusInternalServerError, nil)
		return
	}

	// return  200 to client
	writeJSON(w, http.StatusOK, items)
	return
}

// GetItemByID handles GET /items/{id} — returns a single item.
func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid item ID"))
		return
	}

	item, err := h.store.GetItem(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to get item"))
		return
	}
	if item == nil {
		writeError(w, http.StatusNotFound, fmt.Errorf("item not found"))
		return
	}

	writeJSON(w, http.StatusOK, item)
}

// CreateOrder handles POST /orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("Idempotency-Key header is required"))
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	// Validate and calculate total
	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to get item"))
			return
		}
		if storeItem == nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("item %d not found", item.ItemID))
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

	// Process payment (mock)
	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, _, err := h.store.CreateOrder(r.Context(), idempotencyKey, req.UserID, orderItems, total, status)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("failed to create order"))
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

func (h *Handler) TestRaceCondition(w http.ResponseWriter, r *http.Request) {
	items := []models.LineItem{{
		ItemID:   1,
		Quantity: 120,
		Price:    2500,
	}}

	orderCh := make(chan *models.Order, 2)
	errCh := make(chan error, 2)
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		order, _, err := h.store.CreateOrder(r.Context(), "abc", 1, items, 2500*120, "paid")
		errCh <- err
		orderCh <- order
	}()
	go func() {
		defer wg.Done()
		order, _, err := h.store.CreateOrder(r.Context(), "def", 2, items, 2500*120, "paid")
		errCh <- err
		orderCh <- order
	}()

	wg.Wait()
	close(errCh)
	close(orderCh)

	for err := range errCh {
		if err != nil {
			log.Println("order creation error:", err)
		}
	}

	for order := range orderCh {
		log.Println("order created:", order)
	}

	w.WriteHeader(http.StatusOK)
}

func (h *Handler) RedisCreateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	var req RedisCreateItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid request body"))
		return
	}

	item := &models.Item{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}
	if err := h.redis.CreateItem(r.Context(), item); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	writeJSON(w, http.StatusCreated, item)
}

func (h *Handler) RedisUpdateItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 3 || pathParts[0] != "redis" || pathParts[1] != "items" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}

	itemID, err := strconv.Atoi(pathParts[2])
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid item ID"))
		return
	}

	name := r.URL.Query().Get("name")
	description := r.URL.Query().Get("description")
	priceStr := r.URL.Query().Get("price")
	stockStr := r.URL.Query().Get("stock")

	existing, err := h.redis.GetItem(r.Context(), itemID)
	if err != nil {
		if errors.Is(err, store.ErrItemNotFound) {
			writeError(w, http.StatusNotFound, fmt.Errorf("item %d not found", itemID))
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	if name != "" {
		existing.Name = name
	}
	if description != "" {
		existing.Description = description
	}
	if priceStr != "" {
		price, err := strconv.Atoi(priceStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid price"))
			return
		}
		existing.Price = price
	}
	if stockStr != "" {
		stock, err := strconv.Atoi(stockStr)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Errorf("invalid stock"))
			return
		}
		existing.Stock = stock
	}

	if err := h.redis.UpdateItem(r.Context(), existing); err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	writeJSON(w, http.StatusOK, existing)
}

func (h *Handler) RedisDeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) != 3 || pathParts[0] != "redis" || pathParts[1] != "items" {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid path"))
		return
	}

	itemID, err := strconv.Atoi(pathParts[2])
	if err != nil {
		writeError(w, http.StatusBadRequest, fmt.Errorf("invalid item ID"))
		return
	}

	if err := h.redis.DeleteItem(r.Context(), itemID); err != nil {
		if errors.Is(err, store.ErrItemNotFound) {
			writeError(w, http.StatusNotFound, fmt.Errorf("item %d not found", itemID))
			return
		}
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) RedisGetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("method not allowed"))
		return
	}

	items, err := h.redis.ListItems(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Errorf("internal server error"))
		return
	}

	writeJSON(w, http.StatusOK, items)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, err error) {
	bytes, marshalErr := json.Marshal(map[string]any{
		"message": err.Error(),
	})
	if marshalErr != nil {
		http.Error(w, marshalErr.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(bytes)
}
