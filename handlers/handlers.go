package handlers

import (
	"bytes"
	"checkout-api/models"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"time"

	"net/http"
	"strconv"
	"strings"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateUserCartItem(id int,itemID int, quantity int) (*models.Cart, error)
	RemoveItemFromCart(userID int, itemID int) *models.Cart
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SetIdempotencyRecord(key string, record *models.IdempotencyRecord)
	DeleteUserCart(userID int)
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

type DeleteOrderRequest struct{
	UserID int `json:"user_id"`	
}

type PlaceOrderRequest struct{
	UserID int `json:"user_id"`	
}

//PatchRequest
type PatchCartItemRequest struct {
    UserID   int `json:"user_id"`
    Quantity int `json:"quantity"`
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

	// Process payment (mock)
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

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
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

func (h* Handler) UpdateItemQuantityInCart(w http.ResponseWriter, r* http.Request){
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w,"Invalid item ID", http.StatusBadRequest)
		return
	}

	var req PatchCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil{
		http.Error(w, "cart does not exists", http.StatusNotFound)
		return
	}

	cart, err = h.store.UpdateUserCartItem(req.UserID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, cart)

}

func (h* Handler) DeleteItemInCart(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}	
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w,"Invalid item ID", http.StatusBadRequest)
	}

	var req DeleteOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil{
		http.Error(w, "cart does not exists", http.StatusNotFound)
		return
	}

	cart = h.store.RemoveItemFromCart(req.UserID,itemID)
	writeJSON(w,http.StatusNoContent,nil)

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

func (h *Handler) PlaceOrderFromCart(w http.ResponseWriter, r *http.Request){
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == ""{
		http.Error(w,"idempotency-key missing", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil{
		http.Error(w,"error reading request", http.StatusBadRequest)
		return
	}
	r.Body.Close()

	hash :=  sha256.Sum256(bodyBytes)
	hashStr := hex.EncodeToString(hash[:])

	cached := h.store.GetIdempotencyRecord(idempotencyKey)
	if cached != nil{
		if cached.RequestHash == hashStr {
        	w.Header().Set("Content-Type", "application/json")
        	w.WriteHeader(cached.StatusCode)
        	w.Write(cached.ResponseBody)
        	return
		}
		http.Error(w, "idempotency key conflict", http.StatusConflict)
		return
	}

	var req PlaceOrderRequest
	if err := json.NewDecoder(bytes.NewReader(bodyBytes)).Decode(&req); err != nil {
    	http.Error(w, "invalid request body", http.StatusBadRequest)
    	return
	}

	cart := h.store.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w,"cart not found", http.StatusNotFound)
		return
	}

	if len(cart.Items) == 0 {
		http.Error(w,"cart is empty", http.StatusBadRequest)
		return
	}

	total := 0
	for _, li := range cart.Items {
    	storeItem := h.store.GetItem(li.ItemID)
    	if storeItem == nil {
    	    http.Error(w, fmt.Sprintf("item %d not found", li.ItemID), http.StatusBadRequest)
    	    return
    	}
    	total += storeItem.Price * li.Quantity
	}
	paymentResult := mockProcessPayment(total)
	status := "paid"
	if !paymentResult.Success{
		status = "failed"
	}

	order := h.store.CreateOrder(req.UserID,cart.Items,total,status)

	resp := map[string]any{
		"order": order,
		"payment": paymentResult,
	}

	statusCode := http.StatusCreated
	if !paymentResult.Success{
		statusCode = http.StatusPaymentRequired
	} else {
		h.store.DeleteUserCart(req.UserID) // Delete cart on success
	}

	respBody, _ := json.Marshal(resp)

	h.store.SetIdempotencyRecord(idempotencyKey, &models.IdempotencyRecord{
		RequestHash: 	hashStr,
		StatusCode:		statusCode,
		ResponseBody: 	respBody,
		ExpiresAt:  	time.Now().Add(time.Hour*24),
	})

	// writeJSON(w,statusCode,respBody) json already encoded
	w.WriteHeader(statusCode)
	w.Write(respBody)

}
