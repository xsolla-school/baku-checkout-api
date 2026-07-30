package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"checkout-api/models"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int) *models.Order
	GetOrder(id int) *models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	DeleteUserCart(userID int)
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store               ItemStore
	idempotencyRequests map[string]int
	idempotencyOrders   map[string]*CreateOrderResponse
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore) *Handler {
	return &Handler{
		store:             s,
		idempotencyOrders: make(map[string]*CreateOrderResponse),
	}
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

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items := h.store.GetItems()
	writeJSON(w, http.StatusOK, items)
}

// GetItemByID handles GET /items/{id} — returns a single item.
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

	item := h.store.GetItem(id)
	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type CreateOrderResponse struct {
	Order   *models.Order  `json:"order"`
	Payment *PaymentResult `json:"payment"`
}

// CreateOrder handles POST /user/orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "idempotency key is mandatory", http.StatusBadRequest)
		return
	}

	if v, ok := h.idempotencyRequests[idempotencyKey]; ok && v != req.UserID {
		http.Error(w, "idempotency key collision", http.StatusConflict)
		return
	}

	if res, ok := h.idempotencyOrders[idempotencyKey]; ok && res.Payment.Success {
		if res.Order.UserID != req.UserID {
			http.Error(w, "idempotency key collision", http.StatusConflict)
			return
		}
		w.Header().Set("Cache-Control", "max-age=86400")
		writeJSON(w, http.StatusCreated, res)
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w, "cart is empty", http.StatusNotFound)
		return
	}

	// Validate and calculate total
	total := 0
	orderItems := make([]models.LineItem, 0, len(cart.Items))
	for _, item := range cart.Items {
		storeItem := h.store.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		itemTotal := storeItem.Price * item.Quantity
		total += itemTotal
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	order := h.store.CreateOrder(req.UserID)
	// Process payment (mock)
	paymentResult := mockProcessPayment(total)

	status := models.PaymentStatusPaid
	if !paymentResult.Success {
		status = models.PaymentStatusFailed
	}

	order.Status = status

	res := CreateOrderResponse{
		Order:   order,
		Payment: &paymentResult,
	}
	h.idempotencyOrders[idempotencyKey] = &res

	if paymentResult.Success {
		w.Header().Set("Cache-Control", "max-age=86400")
		writeJSON(w, http.StatusCreated, res)
		h.store.DeleteUserCart(order.UserID)
	} else {
		writeJSON(w, http.StatusPaymentRequired, res)
	}
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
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

	if h.store.GetUserCart(req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := h.store.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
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
	writeJSON(w, http.StatusCreated, userCart)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(w, "missing X-User-ID header", http.StatusBadRequest)
		return
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(userID)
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

type UpdateCartItemQuantityRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (h *Handler) UpdateCartItemQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UpdateCartItemQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "quantity must be positive", http.StatusBadRequest)
		return
	}

	itemIDStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w, "cart is empty", http.StatusNotFound)
		return
	}

	var changed bool
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			storeItem := h.store.GetItem(item.ItemID)
			if storeItem == nil {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			cart.Items[i].Quantity = req.Quantity
			cart.Items[i].Price = storeItem.Price * req.Quantity
			changed = true
		}
	}
	if !changed {
		http.Error(w, "item not in cart", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(w, "missing X-User-ID header", http.StatusBadRequest)
		return
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	itemIDStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(userID)
	if cart == nil {
		http.Error(w, "cart is empty", http.StatusNotFound)
		return
	}

	var changed bool
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items = slices.Delete(cart.Items, i, i+1)
			changed = true
			break
		}
	}
	if !changed {
		http.Error(w, "item not in cart", http.StatusNotFound)
		return
	}

	if len(cart.Items) == 0 {
		h.store.DeleteUserCart(userID)
	}

	w.WriteHeader(http.StatusNoContent)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
