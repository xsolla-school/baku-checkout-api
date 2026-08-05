package handlers

import (
	"bytes"
	"checkout-api/models"
	"checkout-api/store"
	"context" // Bunu əlavə etdik
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5" // Bunu əlavə etdik
)

type ItemStore interface {
	GetConn() *pgx.Conn
	GetItems(ctx context.Context, category string, sortBy string) ([]*models.Item, error)
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrders() []*models.Order
	GetOrdersByUserID(userID int) []*models.Order
	GetUsers() []*models.User
	GetUserByID(userID int) *models.User
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	DeleteUserCart(userID int)
	UpdateCartItem(userID int, itemID int, quantity int) bool
	RemoveCartItem(userID int, itemID int) bool
	GetIdempotency(key string) (*store.IdempotencyRecord, bool)
	SaveIdempotency(key string, statusCode int, responseBody []byte, requestBody []byte)
	ProcessPaymentWithRetries() store.PaymentResult
}

type Handler struct {
	store ItemStore
}

func NewHandler(s ItemStore) *Handler {
	return &Handler{store: s}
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

type RemoveCartItemRequest struct {
	UserID int `json:"user_id"`
}

type GetUserCartRequest struct {
	UserID int `json:"user_id"`
}

type CreateOrderFromCartRequest struct {
	UserID int `json:"user_id"`
}

type IdempotencyRecord struct {
	Response   []byte
	StatusCode int
	Expiry     time.Time
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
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

	if !h.store.UpdateCartItem(req.UserID, itemID, req.Quantity) {
		writeJSON(w, http.StatusOK, map[string]string{"message": "item not found in cart or cart does not exist for this user"})
		return
	}

	cart := h.store.GetUserCart(req.UserID)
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

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if !h.store.RemoveCartItem(req.UserID, itemID) {
		writeJSON(w, http.StatusOK, map[string]string{"message": "item not found in cart or cart does not exist for this user"})
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart != nil && len(cart.Items) == 0 {
		h.store.DeleteUserCart(req.UserID)
	}

	w.WriteHeader(http.StatusNoContent)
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

	bodyBytes, _ := io.ReadAll(r.Body)
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	pgStore := h.store.(*store.PostgresStore)

	if record, exists := pgStore.GetIdempotency(idempotencyKey); exists {

		if !bytes.Equal(record.RequestBody, bodyBytes) {
			http.Error(w, "Idempotency key already used with different payload", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.StatusCode)
		w.Write(record.ResponseBody)
		return
	}

	var req CreateOrderFromCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(w, "cart is empty or does not exist", http.StatusBadRequest)
		return
	}

	total := 0
	for _, item := range cart.Items {
		total += item.Price * item.Quantity
	}

	paymentResult := pgStore.ProcessPaymentWithRetries()

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID, cart.Items, total, status)

	if paymentResult.Success {
		h.store.DeleteUserCart(req.UserID)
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

	pgStore.SaveIdempotency(idempotencyKey, statusCode, responseBody, bodyBytes)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	allowedParams := map[string]bool{"category": true, "sort": true}
	for param := range queryParams {
		if !allowedParams[param] {
			http.Error(w, fmt.Sprintf("Unknown query parameter: '%s'", param), http.StatusBadRequest)
			return
		}
	}

	categoryQuery := queryParams.Get("category")
	sortQuery := queryParams.Get("sort")

	validCategories := map[string]bool{"electronics": true, "mechanics": true}
	if categoryQuery != "" && !validCategories[categoryQuery] {
		http.Error(w, fmt.Sprintf("Invalid category parameter value: '%s'", categoryQuery), http.StatusBadRequest)
		return
	}

	pgStore := h.store.(*store.PostgresStore)
	items, err := pgStore.GetItems(r.Context(), categoryQuery, sortQuery)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	pgStore := h.store.(*store.PostgresStore)
	users := pgStore.GetUsers()
	resp := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		resp = append(resp, models.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}

	pgStore := h.store.(*store.PostgresStore)
	user := pgStore.GetUserByID(id)
	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, models.UserResponse{ID: user.ID, Name: user.Name, Email: user.Email})
}

func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	pgStore := h.store.(*store.PostgresStore)
	writeJSON(w, http.StatusOK, pgStore.GetOrders())
}

func (h *Handler) GetOrdersByUserID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	pgStore := h.store.(*store.PostgresStore)
	writeJSON(w, http.StatusOK, pgStore.GetOrdersByUserID(userID))
}

func (h *Handler) UpdateQuantity(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID path", http.StatusBadRequest)
		return
	}

	var request struct {
		UserID   int `json:"user_id"`
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil || request.Quantity <= 0 {
		http.Error(w, "Invalid request body or quantity", http.StatusBadRequest)
		return
	}

	pgStore := h.store.(*store.PostgresStore)
	if success := pgStore.UpdateCartItem(request.UserID, itemID, request.Quantity); !success {
		http.Error(w, "Item not found in cart", http.StatusNotFound)
		return
	}
	writeJSON(w, http.StatusOK, pgStore.GetUserCart(request.UserID))
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID path", http.StatusBadRequest)
		return
	}

	var request struct {
		UserID int `json:"user_id"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	pgStore := h.store.(*store.PostgresStore)
	if success := pgStore.RemoveCartItem(request.UserID, itemID); !success {
		http.Error(w, "Item not found in cart", http.StatusNotFound)
		return
	}

	cart := pgStore.GetUserCart(request.UserID)
	if cart == nil || len(cart.Items) == 0 {
		pgStore.DeleteUserCart(request.UserID)
	}
	w.WriteHeader(http.StatusNoContent)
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

	item := h.store.GetItem(id)
	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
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
			Price:    storeItem.Price,
		})
	}

	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID, orderItems, total, status)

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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

type SignUpRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Username == "" || req.Password == "" {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	pgStore, ok := h.store.(*store.PostgresStore)
	if !ok {
		http.Error(w, "internal store error", http.StatusInternalServerError)
		return
	}

	var userID int
	err := pgStore.GetConn().QueryRow(r.Context(),
		"INSERT INTO users (username, password) VALUES ($1, $2) RETURNING id",
		req.Username, req.Password,
	).Scan(&userID)

	if err != nil {
		http.Error(w, "username already exists or DB error", http.StatusConflict)
		return
	}

	writeJSON(w, http.StatusCreated, map[string]any{"id": userID, "username": req.Username})
}
