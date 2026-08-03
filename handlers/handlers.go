package handlers

import (
	"checkout-api/models"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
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
	GetOrdersByUserId(userID int) []*models.Order

	GetCart(userID int) *models.Cart
	UpsertCartItem(userID, itemID, quantity int) *models.Cart
	RemoveCartItem(userID, itemID int) (cart *models.Cart, deleted bool, found bool)
	DeleteCart(userID int)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(key, requestHash string, statusCode int, body []byte)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}


func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	items := handler.itemStore.GetItems()

	query := request.URL.Query()

	if category := query.Get("category"); category != "" {
		filtered := make([]*models.Item, 0, len(items))
		for _, item := range items {
			if strings.EqualFold(item.Category, category) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if sortParam := query.Get("sort"); sortParam != "" {
		descending := strings.HasPrefix(sortParam, "-")
		field := strings.TrimPrefix(sortParam, "-")

		switch field {
		case "price":
			sort.Slice(items, func(i, j int) bool {
				if descending {
					return items[i].Price > items[j].Price
				}
				return items[i].Price < items[j].Price
			})
		case "name":
			sort.Slice(items, func(i, j int) bool {
				if descending {
					return items[i].Name > items[j].Name
				}
				return items[i].Name < items[j].Name
			})
		default:
			http.Error(writer, fmt.Sprintf("unsupported sort field %q", field), http.StatusBadRequest)
			return
		}
	}


	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}


func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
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

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}


const (
	maxPaymentAttempts = 3
	paymentFailureRate = 40 
	initialBackoff     = 100 * time.Millisecond
)

func mockChargePayment() (attempts int) {
	backoff := initialBackoff
	for attempt := 1; attempt <= maxPaymentAttempts; attempt++ {
		attempts = attempt
		success := attempt == maxPaymentAttempts || rand.Intn(100) >= paymentFailureRate
		if success {
			return attempts
		}
		time.Sleep(backoff)
		backoff *= 2 
	}
	return attempts
}

func mockChargeCartPayment() (success bool, attempts int) {
	backoff := initialBackoff
	for attempt := 1; attempt <= maxPaymentAttempts; attempt++ {
		attempts = attempt
		if rand.Intn(100) >= paymentFailureRate {
			return true, attempts
		}
		if attempt < maxPaymentAttempts {
			time.Sleep(backoff)
			backoff *= 2
		}
	}
	return false, attempts
}


func (handler *Handler) CreateOrder(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "order must contain at least one item", http.StatusBadRequest)
		return
	}

	lineItems := make([]models.LineItem, 0, len(req.Items))
	total := 0

	for _, reqItem := range req.Items {
		if reqItem.Quantity <= 0 {
			http.Error(w, fmt.Sprintf("invalid quantity for item %d", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		item := handler.itemStore.GetItem(reqItem.ItemID)
		if item == nil {
			http.Error(w, fmt.Sprintf("item %d not found", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		if item.StockSize < reqItem.Quantity {
			http.Error(w, fmt.Sprintf("insufficient stock for item %d", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: reqItem.Quantity,
			Price:    item.Price,
		})
		total += item.Price * reqItem.Quantity
	}

	mockChargePayment()

	createdOrder := handler.itemStore.CreateOrder(
		req.UserID,
		lineItems,
		total,
		"paid",
	)

	writeJson(w, http.StatusCreated, createdOrder)
}


func (handler *Handler) GetOrderById(writer http.ResponseWriter, request *http.Request) {
	id := strings.TrimPrefix(request.URL.Path, "/users/")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetOrdersByUserId(idInt)
	if item == nil {
		http.Error(writer, fmt.Sprintf("no order found for user %d", idInt), http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}


func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(request.URL.Path, "/users/")
	path = strings.TrimSuffix(path, "/orders")
	// Also handle a possible trailing slash variant: /users/{id}/orders/
	path = strings.TrimSuffix(path, "/")

	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserId(userID)
	writeJson(writer, http.StatusOK, orders)
}

func parseCartItemID(path string) (int, error) {
	trimmed := strings.TrimPrefix(path, "/user/cart/items/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	return strconv.Atoi(trimmed)
}


func (handler *Handler) CartItemHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPatch:
		handler.UpdateCartItem(w, r)
	case http.MethodDelete:
		handler.RemoveCartItem(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}


func (handler *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := parseCartItemID(r.URL.Path)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Task 1: quantity = 0 -> 400
	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(itemID)
	if item == nil {
		http.Error(w, fmt.Sprintf("item %d not found", itemID), http.StatusNotFound)
		return
	}
	if item.StockSize < req.Quantity {
		http.Error(w, fmt.Sprintf("insufficient stock for item %d", itemID), http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.UpsertCartItem(req.UserID, itemID, req.Quantity)
	writeJson(w, http.StatusOK, cart)
}

type RemoveCartItemRequest struct {
	UserID int `json:"user_id"`
}


func (handler *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := parseCartItemID(r.URL.Path)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, _, found := handler.itemStore.RemoveCartItem(req.UserID, itemID)
	if !found {
		http.Error(w, fmt.Sprintf("item %d not found in cart", itemID), http.StatusNotFound)
		return
	}


	w.WriteHeader(http.StatusNoContent)
}

type PlaceOrderRequest struct {
	UserID int `json:"user_id"`
}


func (handler *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Task 3: Idempotency-Key header is required -> 400 if missing.
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	requestHash := fmt.Sprintf("%x", sha256.Sum256(bodyBytes))

	// Task 3: retry with the same key -> replay the cached response.
	if existing := handler.itemStore.GetIdempotencyRecord(idempotencyKey); existing != nil {
		if existing.RequestHash != requestHash {
			// Optional part: same key, different body -> 409 Conflict.
			http.Error(w, "Idempotency-Key was already used with a different request body", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(existing.StatusCode)
		w.Write(existing.ResponseBody)
		return
	}

	var req PlaceOrderRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetCart(req.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}

	lineItems := make([]models.LineItem, 0, len(cart.Items))
	total := 0
	for _, ci := range cart.Items {
		item := handler.itemStore.GetItem(ci.ItemID)
		if item == nil {
			http.Error(w, fmt.Sprintf("item %d in cart no longer exists", ci.ItemID), http.StatusBadRequest)
			return
		}
		if item.StockSize < ci.Quantity {
			http.Error(w, fmt.Sprintf("insufficient stock for item %d", ci.ItemID), http.StatusBadRequest)
			return
		}
		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: ci.Quantity,
			Price:    item.Price,
		})
		total += item.Price * ci.Quantity
	}

	
	success, _ := mockChargeCartPayment()

	var statusCode int
	var responseBody []byte

	if !success {
		
		statusCode = http.StatusPaymentRequired
		responseBody, _ = json.Marshal(map[string]string{"error": "payment failed"})
	} else {
		order := handler.itemStore.CreateOrder(req.UserID, lineItems, total, "paid")
		// Task 3: payment ok -> the cart is deleted.
		handler.itemStore.DeleteCart(req.UserID)
		statusCode = http.StatusCreated
		responseBody, _ = json.Marshal(order)
	}

	
	handler.itemStore.SaveIdempotencyRecord(idempotencyKey, requestHash, statusCode, responseBody)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
