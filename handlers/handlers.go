package handlers

import (
	"bytes"
	"checkout-api/models"
	"checkout-api/store"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrders() []*models.Order
	GetOrdersByUserID(userID int) []*models.Order
	GetUsers() []*models.User
	GetUserByID(userID int) *models.User
	CreateUser(name string, email string, password string) *models.User
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	SaveCart(cart *models.Cart)
	DeleteCart(userID int)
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

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

// --- Item Handlers ---

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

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

	validCategories := map[string]bool{
		"electronics": true,
		"mechanics":   true,
	}

	if categoryQuery != "" && !validCategories[categoryQuery] {
		http.Error(w, fmt.Sprintf("Invalid category parameter value: '%s'", categoryQuery), http.StatusBadRequest)
		return
	}

	if sortQuery != "" && sortQuery != "price" {
		http.Error(w, fmt.Sprintf("Invalid sort parameter value: '%s'", sortQuery), http.StatusBadRequest)
		return
	}

	rawItems := h.store.GetItems()
	var allItems []models.Item
	for _, item := range rawItems {
		if item != nil {
			allItems = append(allItems, *item)
		}
	}

	var filteredItems []models.Item
	if categoryQuery != "" {
		for _, item := range allItems {
			if item.Category == categoryQuery {
				filteredItems = append(filteredItems, item)
			}
		}
	} else {
		filteredItems = allItems
	}

	if sortQuery == "price" {
		sort.Slice(filteredItems, func(i, j int) bool {
			return filteredItems[i].Price > filteredItems[j].Price
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=3600")
	json.NewEncoder(w).Encode(filteredItems)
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

	w.Header().Set("Cache-Control", "public, max-age=3600")
	writeJSON(w, http.StatusOK, item)
}

// --- User Handlers ---

func (h *Handler) GetUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	users := h.store.GetUsers()

	resp := make([]models.UserResponse, 0, len(users))
	for _, user := range users {
		resp = append(resp, models.UserResponse{
			ID:    user.ID,
			Name:  user.Name,
			Email: user.Email,
		})
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) GetUserByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(r.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid id", http.StatusBadRequest)
		return
	}
	user := h.store.GetUserByID(id)
	if user == nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	resp := models.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req struct {
		Name     string `json:"name"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Name) == 0 || len(req.Email) == 0 || len(req.Password) < 8 {
		http.Error(w, "Invalid input parameters", http.StatusBadRequest)
		return
	}

	user := h.store.CreateUser(req.Name, req.Email, req.Password)
	resp := models.UserResponse{
		ID:    user.ID,
		Name:  user.Name,
		Email: user.Email,
	}
	writeJSON(w, http.StatusCreated, resp)
}

// --- Order & History Handlers ---

func (h *Handler) GetOrders(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	orders := h.store.GetOrders()
	writeJSON(w, http.StatusOK, orders)
}

func (h *Handler) GetOrdersByUserID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(pathParts) < 3 {
		http.Error(w, "Invalid path format", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(pathParts[1])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := h.store.GetOrdersByUserID(userID)
	writeJSON(w, http.StatusOK, orders)
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency key not provided", http.StatusBadRequest)
		return
	}

	reqBodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Failed to read request body", http.StatusBadRequest)
		return
	}

	if record, found := h.store.GetIdempotency(idempotencyKey); found {
		if !bytes.Equal(bytes.TrimSpace(record.RequestBody), bytes.TrimSpace(reqBodyBytes)) {
			http.Error(w, "Conflict: Idempotency-Key exists with a different request payload", http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.StatusCode)
		w.Write(record.ResponseBody)
		return
	}

	var req CreateOrderRequest
	if err := json.Unmarshal(reqBodyBytes, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if len(req.Items) == 0 {
		http.Error(w, "Order must contain at least one item", http.StatusBadRequest)
		return
	}

	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		if item.Quantity <= 0 {
			http.Error(w, "Item quantity must be positive", http.StatusBadRequest)
			return
		}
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

	// 5. Payment Processing
	paymentResult := h.store.ProcessPaymentWithRetries()

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID, orderItems, total, status)

	var statusCode int
	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	if paymentResult.Success {
		statusCode = http.StatusCreated
		h.store.DeleteCart(req.UserID)
	} else {
		statusCode = http.StatusPaymentRequired
	}

	bodyBytes, err := json.Marshal(responseData)
	if err == nil {
		h.store.SaveIdempotency(idempotencyKey, statusCode, bodyBytes, reqBodyBytes)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(bodyBytes)
}

// --- Cart Handlers ---

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if h.store.GetUserCart(req.UserID) != nil {
		http.Error(w, "Cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "Cannot create empty cart", http.StatusBadRequest)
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
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(w, "Missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "Invalid X-User-ID header", http.StatusBadRequest)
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

func (h *Handler) UpdateQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		idStr = strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	}
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid ID path", http.StatusBadRequest)
		return
	}

	var request struct {
		UserID   int `json:"user_id"`
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	if request.Quantity <= 0 {
		http.Error(w, "Quantity must be positive", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(request.UserID)
	if cart == nil {
		http.Error(w, "Cart not found", http.StatusNotFound)
		return
	}

	itemFound := false
	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = request.Quantity
			itemFound = true
			break
		}
	}

	if !itemFound {
		http.Error(w, "Item not found in cart", http.StatusNotFound)
		return
	}

	h.store.SaveCart(cart)
	writeJSON(w, http.StatusOK, cart) // Yenilənmiş Səbət Qaytarılır
}

func (h *Handler) DeleteItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")
	if idStr == "" {
		idStr = strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	}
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

	cart := h.store.GetUserCart(request.UserID)
	if cart == nil {
		http.Error(w, "Cart not found", http.StatusNotFound)
		return
	}

	itemFound := false
	for i, item := range cart.Items {
		if item.ItemID == itemID {
			cart.Items = append(cart.Items[:i], cart.Items[i+1:]...)
			itemFound = true
			break
		}
	}

	if !itemFound {
		http.Error(w, "Item not found in cart", http.StatusNotFound)
		return
	}

	if len(cart.Items) == 0 {
		h.store.DeleteCart(request.UserID)
	} else {
		h.store.SaveCart(cart)
	}

	w.WriteHeader(http.StatusNoContent) // 204 No Content
}
