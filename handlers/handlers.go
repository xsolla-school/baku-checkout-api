package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"checkout-api/models"
	"checkout-api/store"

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
	GetIdempotency(ctx context.Context, key string) (*models.IdempotencyRecord, error)
	SaveIdempotency(ctx context.Context, key string, record *models.IdempotencyRecord) error
	CreateUser(ctx context.Context, username, password string) (*models.User, error)
	ExistsItem(ctx context.Context, itemID int) (bool, error)
	UpdateStock(ctx context.Context, itemID, numberToAdd int) error
}

type Handler struct {
	store       ItemStore
	reviewStore store.ReviewStore
}

func NewHandler(s ItemStore, rs store.ReviewStore) *Handler {
	return &Handler{
		store:       s,
		reviewStore: rs,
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

type CreateUserRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type UserResponse struct {
	Id        int       `json:"id"`
	Username  string    `json:"username"`
	CreatedAt time.Time `json:"created_at"`
}

type UpdateStockRequest struct {
	NumberToAdd int `json:"number_to_add"`
	ItemId      int `json:"item_id"`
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
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if cart != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
			return
		}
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
		UserID: req.UserID,
		Items:  orderItems,
	}

	if err := h.store.CreateUserCart(r.Context(), userCart); err != nil {
		http.Error(w, "failed to save cart", http.StatusInternalServerError)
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
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if !updated {
		writeJSON(w, http.StatusOK, map[string]string{"message": "item not found in cart or cart does not exist for this user"})
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		fmt.Println(err.Error())
		http.Error(w, "database error", http.StatusInternalServerError)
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

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	removed, err := h.store.RemoveCartItem(r.Context(), req.UserID, itemID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if !removed {
		writeJSON(w, http.StatusOK, map[string]string{"message": "item not found in cart or cart does not exist for this user"})
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if cart != nil && len(cart.Items) == 0 {
		_ = h.store.DeleteUserCart(r.Context(), req.UserID)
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

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if cart == nil {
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
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	record, err := h.store.GetIdempotency(r.Context(), idempotencyKey)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if record != nil {
		if time.Now().Before(record.Expiry) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.StatusCode)
			w.Write(record.Response)
			return
		}
	}

	var req CreateOrderFromCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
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
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	if paymentResult.Success {
		_ = h.store.DeleteUserCart(r.Context(), req.UserID)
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

	recordToSave := &models.IdempotencyRecord{
		Response:   responseBody,
		StatusCode: statusCode,
		Expiry:     time.Now().Add(24 * time.Hour),
	}
	_ = h.store.SaveIdempotency(r.Context(), idempotencyKey, recordToSave)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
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
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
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

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate and calculate total
	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			http.Error(w, "database error", http.StatusInternalServerError)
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

	// Process payment (mock)
	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order, err := h.store.CreateOrder(r.Context(), req.UserID, orderItems, total, status)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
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

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Username) <= 3 {
		http.Error(w, "username should be more than 3 characters", http.StatusBadRequest)
		return
	}
	if len(req.Username) > 50 {
		http.Error(w, "username should not exceed 50 characters", http.StatusBadRequest)
		return
	}
	if len(req.Password) <= 5 {
		http.Error(w, "password should be more than 5", http.StatusBadRequest)
		return
	}
	// todo хранить пароль как массив байтов
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(w, fmt.Sprintf("hashing error: %s", err.Error()), http.StatusInternalServerError)
		return
	}
	req.Password = string(hashedPassword)

	createdUser, err := h.store.CreateUser(r.Context(), req.Username, req.Password)
	if err != nil {
		http.Error(w, fmt.Sprintf("database error: %s", err.Error()), http.StatusConflict)
		return
	}
	userResponse := UserResponse{
		Id:        createdUser.ID,
		Username:  createdUser.Username,
		CreatedAt: createdUser.CreatedAt,
	}

	writeJSON(w, http.StatusCreated, userResponse)
}

func (h *Handler) ExistsItemById(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/exists/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	existsItem, err := h.store.ExistsItem(r.Context(), id)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, existsItem)
}

func (h *Handler) UpdateStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req UpdateStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.ItemId <= 0 {
		http.Error(w, "Item id should be more than 0", http.StatusBadRequest)
		return
	}
	if req.NumberToAdd <= 0 {
		http.Error(w, "Number to add should be greater than 0", http.StatusBadRequest)
		return
	}

	err := h.store.UpdateStock(r.Context(), req.ItemId, req.NumberToAdd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, nil)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := strings.TrimPrefix(r.URL.Path, "/items/")
	itemIDStr = strings.TrimSuffix(itemIDStr, "/reviews")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var review models.Review
	if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if review.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}
	if review.Rating < 1 || review.Rating > 5 {
		http.Error(w, "Rating must be between 1 and 5", http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(review.Text) == "" {
		http.Error(w, "Review text cannot be empty", http.StatusBadRequest)
		return
	}

	// Verify that the item actually exists in Postgres
	item, err := h.store.GetItem(r.Context(), itemID)
	if err != nil {
		http.Error(w, "Database error while verifying item", http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, "Item does not exist", http.StatusNotFound)
		return
	}

	review.ItemID = itemID

	if err := h.reviewStore.CreateReview(r.Context(), &review); err != nil {
		http.Error(w, "Failed to create review", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, review)
}

func (h *Handler) GetItemReviews(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := strings.TrimPrefix(r.URL.Path, "/items/")
	itemIDStr = strings.TrimSuffix(itemIDStr, "/reviews")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	reviews, err := h.reviewStore.GetReviewsByItem(r.Context(), itemID)
	if err != nil {
		http.Error(w, "Failed to fetch reviews", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, reviews)
}

func (h *Handler) GetReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reviewID := strings.TrimPrefix(r.URL.Path, "/reviews/")

	review, err := h.reviewStore.GetReviewByID(r.Context(), reviewID)
	if err != nil {
		http.Error(w, "Failed to fetch review", http.StatusInternalServerError)
		return
	}
	if review == nil {
		http.Error(w, "Review not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, review)
}

func (h *Handler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reviewID := strings.TrimPrefix(r.URL.Path, "/reviews/")

	var update models.Review
	if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	err := h.reviewStore.UpdateReview(r.Context(), reviewID, &update)
	if err != nil {
		if err.Error() == "review not found" {
			http.Error(w, "Review not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to update review", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	reviewID := strings.TrimPrefix(r.URL.Path, "/reviews/")

	err := h.reviewStore.DeleteReview(r.Context(), reviewID)
	if err != nil {
		if err.Error() == "review not found" {
			http.Error(w, "Review not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Failed to delete review", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
