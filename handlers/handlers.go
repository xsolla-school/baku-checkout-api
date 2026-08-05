package handlers

import (
	"bytes"
	"checkout-api/middleware"
	"checkout-api/models"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error)
	RemoveCartItem(userID int, itemID int) (int, error)
	PlaceUserOrder(userID int) (*models.Order, int, error)
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrders(userID int) []*models.Order
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(key string, statusCode int, body []byte)
	CreateUser(username, email, password string) (*models.User, error)
	GetUserByEmail(email string) (*models.User, error)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

type UpdateCartItemRequest struct {
	Quantity int `json:"quantity"`
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

type PlaceOrderRequest struct {
	UserID int `json:"user_id"`
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	writer.Header().Set("Cache-Control", "public,max-age=60")
	items := handler.itemStore.GetItems()
	query := request.URL.Query()

	category := strings.ToLower(query.Get("category"))
	sortBy := query.Get("sort")

	if category != "" {
		filtered := make([]*models.Item, 0)
		for _, item := range items {
			if strings.ToLower(item.Category) == category {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "Item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CartItems(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		handler.handleUpdateCartItem(w, r, itemID)
	case http.MethodDelete:
		handler.handleDeleteCartItem(w, r, itemID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
func (handler *Handler) handleUpdateCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	// Extract authenticated userID from context set by AuthMiddleware
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: User context missing", http.StatusUnauthorized)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	// Call store using the JWT user ID instead of req.UserID
	updatedCart, statusCode, err := handler.itemStore.UpdateCartItem(userID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	writeJson(w, statusCode, updatedCart)
}

func (handler *Handler) handleDeleteCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	// Extract authenticated userID from context set by AuthMiddleware
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: User context missing", http.StatusUnauthorized)
		return
	}

	// Call store using the JWT user ID
	statusCode, err := handler.itemStore.RemoveCartItem(userID, itemID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func (handler *Handler) PlaceUserOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	if cachedRecord := handler.itemStore.GetIdempotencyRecord(idempotencyKey); cachedRecord != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache-Hit", "true")
		w.WriteHeader(cachedRecord.StatusCode)
		w.Write(cachedRecord.ResponseBody)
		return
	}

	var req PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	paymentSuccess := processPaymentWithRetries()
	if !paymentSuccess {
		errPayload := map[string]string{"error": "Payment failed"}
		bodyBytes, _ := json.Marshal(errPayload)

		handler.itemStore.SaveIdempotencyRecord(idempotencyKey, http.StatusPaymentRequired, bodyBytes)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write(bodyBytes)
		return
	}

	order, statusCode, err := handler.itemStore.PlaceUserOrder(req.UserID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	bodyBytes, err := json.Marshal(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	handler.itemStore.SaveIdempotencyRecord(idempotencyKey, http.StatusCreated, bodyBytes)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(bodyBytes)
}

func processPaymentWithRetries() bool {
	delays := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
	}

	for i, delay := range delays {
		if err := mockPayment(); err == nil {
			return true
		}
		if i < len(delays)-1 {
			time.Sleep(delay)
		}
	}
	return false
}

func mockPayment() error {
	if rand.Intn(2) == 0 {
		return errors.New("payment failed")
	}
	return nil
}

func (handler *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var orderRequest CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&orderRequest)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if len(orderRequest.Items) == 0 {
		http.Error(w, "Order must contain at least one item", http.StatusBadRequest)
		return
	}

	var lines []models.LineItem
	total := 0

	for _, requestedItem := range orderRequest.Items {
		if requestedItem.Quantity <= 0 {
			http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
			return
		}

		storeItem := handler.itemStore.GetItem(requestedItem.ItemID)
		if storeItem == nil {
			http.Error(w, "Item not found", http.StatusBadRequest)
			return
		}

		if storeItem.StockSize < requestedItem.Quantity {
			http.Error(w, "Insufficient stock", http.StatusBadRequest)
			return
		}

		lineItem := models.LineItem{
			ItemID:   storeItem.ID,
			Quantity: requestedItem.Quantity,
			Price:    storeItem.Price,
		}

		lines = append(lines, lineItem)
		total += storeItem.Price * requestedItem.Quantity
	}

	if !processPaymentWithRetries() {
		http.Error(w, "Payment failed", http.StatusInternalServerError)
		return
	}

	order := handler.itemStore.CreateOrder(
		orderRequest.UserID,
		lines,
		total,
		"paid",
	)
	writeJson(w, http.StatusCreated, order)
}

func (handler *Handler) History(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrders(userID)
	if orders == nil {
		orders = []*models.Order{}
	}

	writeJson(w, http.StatusOK, orders)
}

var jwtSecret = []byte("your-super-secret-key") // Replace with env variable in production

func generateJWT(userID int) (string, error) {
	claims := jwt.MapClaims{
		"user_id": userID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(jwtSecret)
}

func (handler *Handler) Register(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Email == "" || req.Password == "" {
		http.Error(w, "Username, email, and password are required", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.CreateUser(req.Username, req.Email, req.Password)
	if err != nil {
		http.Error(w, "Failed to create user (username or email may already exist)", http.StatusBadRequest)
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusCreated, models.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func (handler *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.GetUserByEmail(req.Email)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "Invalid email or password", http.StatusUnauthorized)
		return
	}

	token, err := generateJWT(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, models.AuthResponse{
		Token: token,
		User:  *user,
	})
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	writer.Write(buf.Bytes())
}
