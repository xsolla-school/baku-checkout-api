package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"strconv"
	"strings"
	"time"

	"checkout-api/models"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserID(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) (*models.Cart, error)
	UpdateUserCartItemQuantity(userID int, itemID int, quantity int) *models.Cart
	DeleteUserCartItem(userID int, itemID int) *models.Cart
	GetIdempotencyResult(key string) *models.IdempotencyResult
	SaveIdempotencyResult(key string, result models.IdempotencyResult)
	DeleteCart(userID int)
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store ItemStore
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore) *Handler {
	return &Handler{store: s}
}

// CreateOrderRequest is the payload for POST /orders.
type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

// PaymentResult represents a response from the payment provider.
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

// mockProcessPayment simulates a payment provider call.
func mockProcessPayment() PaymentResult {
	if rand.Intn(2) == 0 {
		return PaymentResult{
			Success: false,
			Error:   "Payment process fail",
		}
	}

	return PaymentResult{
		Success:       true,
		TransactionID: fmt.Sprintf("%d", time.Now().UnixNano()),
	}
}

func processPaymentWithRetry() PaymentResult {
	backoffs := 100 * time.Millisecond

	var paymentResult PaymentResult

	for i := 0; i < 4; i++ {
		paymentResult = mockProcessPayment()
		if paymentResult.Success {
			return paymentResult
		}

		if i < 3 {
			time.Sleep(backoffs)
			backoffs *= 2
		}
	}
	return paymentResult
}

// GetItems handles GET /items â€” returns all available items.
func (h *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items := h.store.GetItems()
	writeJSON(writer, http.StatusOK, items)
}

// GetItemByID handles GET /items/{id} â€” returns a single item.
func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idString := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := h.store.GetItem(id)
	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

// CreateOrder handles POST /orders â€” creates an order with mock payment.
func (h *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate and calculate total
	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := h.store.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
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
	paymentResult := processPaymentWithRetry()

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID, orderItems, total, status)

	if paymentResult.Success {
		writeJSON(writer, http.StatusCreated, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	} else {
		writeJSON(writer, http.StatusPaymentRequired, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	}
}

func (h *Handler) GetOrdersByUserID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(request.URL.Path, "/users/")
	userIDString := strings.TrimSuffix(path, "/orders")
	userIDString = strings.TrimSuffix(userIDString, "/")

	userID, err := strconv.Atoi(userIDString)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}
	items := h.store.GetOrdersByUserID(userID)
	writeJSON(writer, http.StatusOK, items)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(writer http.ResponseWriter, status int, v any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	err := json.NewEncoder(writer).Encode(v)
	if err != nil {
		return
	}
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) CreateUserCartAndAddItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if cart, _ := h.store.GetUserCart(req.UserID); cart != nil {
		http.Error(writer, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(writer, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := h.store.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: req.UserID,
		Items:  orderItems,
	}

	h.store.CreateUserCart(userCart)
	writeJSON(writer, http.StatusCreated, userCart)
}

func (h *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := request.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart, err := h.store.GetUserCart(userID)

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
	}
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJSON(writer, http.StatusOK, emptyCart)
		return
	}

	writeJSON(writer, http.StatusOK, cart)
}

type UpdateUserCartQuantityRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (h *Handler) UpdateUserCartQuantity(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemIDInt, err := strconv.Atoi(itemIDString)
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return
	}

	var req UpdateUserCartQuantityRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 || req.Quantity <= 0 {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	if cart, _ := h.store.GetUserCart(req.UserID); cart == nil {
		http.Error(writer, "cart not found", http.StatusNotFound)
		return
	}
	updatedCart := h.store.UpdateUserCartItemQuantity(req.UserID, itemIDInt, req.Quantity)
	if updatedCart == nil {
		http.Error(writer, "items not found", http.StatusNotFound)
		return
	}
	writeJSON(writer, http.StatusOK, updatedCart)
}

type DeleteUserCartRequest struct {
	UserID int `json:"user_id"`
}

func (h *Handler) DeleteUserCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodDelete {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemIDInt, err := strconv.Atoi(itemIDString)
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return
	}

	var req DeleteUserCartRequest

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.UserID <= 0 {
		http.Error(writer, "invalid user_id", http.StatusBadRequest)
		return
	}

	if cart, _ := h.store.GetUserCart(req.UserID); cart == nil {
		http.Error(writer, "cart not found", http.StatusNotFound)
		return
	}

	deletedCart := h.store.DeleteUserCartItem(req.UserID, itemIDInt)
	if deletedCart == nil {
		http.Error(writer, "items not found", http.StatusNotFound)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
	//writeJSON(writer, http.StatusNoContent, deletedCart)
}

type PlaceOrderRequest struct {
	UserID int `json:"user_id"`
}

func (h *Handler) PlaceOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(writer, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}

	requestBody, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if cached := h.store.GetIdempotencyResult(idempotencyKey); cached != nil {
		if cached.RequestBody != string(requestBody) {
			http.Error(writer, "conflicting idempotent request body", http.StatusConflict)
			return
		}
		writeJSON(writer, cached.StatusCode, cached.Body)
		return
	}

	var req PlaceOrderRequest

	if err := json.Unmarshal(requestBody, &req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(writer, "invalid user_id", http.StatusBadRequest)
		return
	}

	cart, _ := h.store.GetUserCart(req.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(writer, "cart not found", http.StatusNotFound)
		return
	}

	total := 0
	for _, lineItem := range cart.Items {
		item := h.store.GetItem(lineItem.ItemID)
		if item == nil {
			http.Error(writer, fmt.Sprintf("item %d not found", lineItem.ItemID), http.StatusBadRequest)
			return
		}
		if lineItem.Quantity > item.Stock {
			http.Error(writer, fmt.Sprintf("item %d does not have enough stock", lineItem.ItemID), http.StatusBadRequest)
			return
		}
		total += lineItem.Price * lineItem.Quantity
	}

	paymentResult := processPaymentWithRetry()

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID, cart.Items, total, status)

	response := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	if paymentResult.Success {
		h.store.DeleteCart(req.UserID)
		h.store.SaveIdempotencyResult(idempotencyKey, models.IdempotencyResult{
			StatusCode: http.StatusCreated,
			Body:       response,
			CreatedAt:  time.Now(),
		})
		writeJSON(writer, http.StatusCreated, response)
		return
	}

	h.store.SaveIdempotencyResult(idempotencyKey, models.IdempotencyResult{
		StatusCode:  http.StatusPaymentRequired,
		Body:        response,
		RequestBody: string(requestBody),
		CreatedAt:   time.Now(),
	})
	writeJSON(writer, http.StatusPaymentRequired, response)
}
