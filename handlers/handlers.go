package handlers

import (
	"bytes"
	"checkout-api/models"
	"checkout-api/service"
	"encoding/json"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	GetOrdersByUserID(userID int) []*models.Order
	GetUserCart(userID int) *models.Cart
	UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error)
	RemoveCartItem(userID int, itemID int) (bool, error)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(key string, record *models.IdempotencyRecord)
	ReserveIdempotencyKey(key string) bool
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store       ItemStore
	service     *service.OrderService
	cartService *service.CartService
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore, svc *service.OrderService, cartSvc *service.CartService) *Handler {
	return &Handler{store: s, service: svc, cartService: cartSvc}
}

// CreateOrderRequest is the payload for POST /orders.
type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items := h.store.GetItems()

	query := r.URL.Query()
	categoryFilter := query.Get("category")
	sortBy := query.Get("sort")

	var filteredItems []*models.Item
	for _, item := range items {
		if categoryFilter == "" || strings.EqualFold(item.Category, categoryFilter) {
			filteredItems = append(filteredItems, item)
		}
	}

	if sortBy == "price" {
		sort.Slice(filteredItems, func(i, j int) bool {
			return filteredItems[i].Price < filteredItems[j].Price
		})
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, filteredItems)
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

// CreateOrder handles POST /orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// idempotency check
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, `{"error":"missing_idempotency_key"}`, http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Try to atomically reserve the idempotency key BEFORE processing
	if !h.store.ReserveIdempotencyKey(idempotencyKey) {
		record := h.store.GetIdempotencyRecord(idempotencyKey)

		// If record is nil or ResponseCode is 0, another request is currently processing this key
		if record == nil || record.ResponseCode == 0 {
			http.Error(w, `{"error":"request_in_progress"}`, http.StatusConflict)
			return
		}

		// 409 Conflict if same key is used for a different payload
		if string(record.RequestBody) != string(bodyBytes) {
			http.Error(w, `{"error":"conflict_different_body"}`, http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.ResponseCode)
		w.Write(record.ResponseBody)
		return
	}

	// Restore body for decoding
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body format", http.StatusBadRequest)
		return
	}

	var requestedItems []models.LineItem
	for _, item := range req.Items {
		requestedItems = append(requestedItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	order, paymentResult, err := h.service.ProcessOrder(req.UserID, requestedItems)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	code := http.StatusCreated
	if !paymentResult.Success {
		code = http.StatusPaymentRequired
	}

	respData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	respBytes, _ := json.Marshal(respData)

	// Save the successful or declined operation for 24h
	h.store.SaveIdempotencyRecord(idempotencyKey, &models.IdempotencyRecord{
		ResponseCode: code,
		ResponseBody: respBytes,
		RequestBody:  bodyBytes,
		CreatedAt:    time.Now(),
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(respBytes)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v) // can also return an error, but I ignore it currently
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var requestedItems []models.LineItem
	for _, item := range req.Items {
		requestedItems = append(requestedItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	cart, err := h.cartService.CreateCart(req.UserID, requestedItems)

	if err != nil {
		if err == service.ErrCartExists {
			http.Error(w, err.Error(), http.StatusConflict) // 409 Conflict
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 Bad Request
		return
	}

	writeJSON(w, http.StatusCreated, cart)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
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

func (h *Handler) PatchUserCartItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req struct {
		UserID   int `json:"user_id"`
		Quantity int `json:"quantity"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	updatedCart, err := h.store.UpdateCartItemQuantity(req.UserID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, updatedCart)
}

func (h *Handler) DeleteUserCartItem(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req struct {
		UserID int `json:"user_id"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, err = h.store.RemoveCartItem(req.UserID, itemID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(req.URL.Path, "/users/")
	parts := strings.Split(path, "/")

	if len(parts) < 2 || parts[1] != "orders" {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	userOrders := h.store.GetOrdersByUserID(userID)
	writeJSON(w, http.StatusOK, userOrders)
}

// HandleCart dispatches /user/cart requests based on the HTTP method.
func (h *Handler) HandleCart(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		h.GetUserCart(w, r)
	case http.MethodPost:
		h.CreateUserCartAndAddItems(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleCartItems dispatches /user/cart/items/ requests based on the HTTP method.
func (h *Handler) HandleCartItems(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPatch:
		h.PatchUserCartItem(w, r)
	case http.MethodDelete:
		h.DeleteUserCartItem(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
