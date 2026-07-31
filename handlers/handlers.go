package handlers

import (
	"checkout-api/models"
	"checkout-api/store"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(sort, category string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, status string) (*models.Order, error)
	GetOrderHistory(userId int) []*models.Order
	CreateUserCart(cart *models.Cart)
	UpdateCartItemQuantity(userId int, itemId int, newQuantity int) (*models.Cart, error)
	DeleteCartItem(userID int, itemID int) error
	GetIdempotencyRecord(key string) (*store.IdempotencyRecord, bool)
	SaveIdempotencyRecord(key string, rec *store.IdempotencyRecord)
	GetUserCart(userID int) (*models.Cart, error)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}
type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}
type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}
type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (handler *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if cart, _ := handler.itemStore.GetUserCart(req.UserID); cart != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := handler.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("item %d not found", item.ItemID), http.StatusBadRequest)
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

	handler.itemStore.CreateUserCart(userCart)
	writeJson(w, http.StatusCreated, userCart)
}

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	// caching
	writer.Header().Set("Cache-Control", "public, max-age=3600")

	// query params for filtering  and  sorting

	sortBy := request.URL.Query().Get("sort")
	category := request.URL.Query().Get("category")

	items := handler.itemStore.GetItems(category, sortBy)
	writeJson(writer, http.StatusOK, items)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return

	}
	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "item not found", http.StatusNotFound)
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-key")
	if idempotencyKey == "" {
		http.Error(writer, "idempotency-key header is required", http.StatusBadRequest)
		return
	}
	bodyBytes, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	if record, exists := handler.itemStore.GetIdempotencyRecord(idempotencyKey); exists {
		if record.RequestBody != string(bodyBytes) {
			http.Error(writer, "idempotency-key payload conflict", http.StatusConflict)
			return
		}
		writer.Header().Set("content-type", "application/json")
		writer.WriteHeader(record.StatusCode)
		writer.Write(record.ResponseBody)
		return
	}

	var req CreateOrderRequest
	//err := json.NewDecoder(request.Body).Decode(&req)
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	status := "paid"
	createdOrder, err := handler.itemStore.CreateOrder(req.UserID, orderItems, status)

	var statusCode int
	var responseBytes []byte
	if err != nil {
		if errors.Is(err, store.ErrPaymentFailed) {
			statusCode = http.StatusPaymentRequired
			responseBytes, _ = json.Marshal(map[string]string{"error": err.Error()})
		} else {
			http.Error(writer, err.Error(), http.StatusBadRequest)
			return
		}
	} else {
		statusCode = http.StatusCreated
		responseBytes, _ = json.Marshal(createdOrder)
	}
	handler.itemStore.SaveIdempotencyRecord(idempotencyKey, &store.IdempotencyRecord{
		RequestBody:  string(bodyBytes),
		StatusCode:   statusCode,
		ResponseBody: responseBytes,
	})
	writer.Header().Set("content-type", "application/json")
	writer.WriteHeader(statusCode)
	writer.Write(responseBytes)

}

func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	trimmedPath := strings.Trim(request.URL.Path, "/")
	parts := strings.Split(trimmedPath, "/")

	if len(parts) != 3 || parts[0] != "users" || parts[2] != "orders" {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	idStr, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	orders := handler.itemStore.GetOrderHistory(idStr)
	writeJson(writer, http.StatusOK, orders)
}
func (handler *Handler) GetUserCart(writer http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart, err := handler.itemStore.GetUserCart(userID)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}
func (handler *Handler) UpdateCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	path := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemId, err := strconv.Atoi(path)
	if err != nil || itemId <= 0 {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}
	var req UpdateCartItemRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Quantity <= 0 {
		http.Error(writer, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}
	updatedCart, err := handler.itemStore.UpdateCartItemQuantity(req.UserID, itemId, req.Quantity)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	writeJson(writer, http.StatusOK, updatedCart)
}
func (handler *Handler) DeleteCartItem(writer http.ResponseWriter, request *http.Request) {

	path := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(path)
	if err != nil || itemID <= 0 {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}
	var req DeleteCartItemRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}
	err = handler.itemStore.DeleteCartItem(req.UserID, itemID)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	writer.WriteHeader(http.StatusNoContent)
}
