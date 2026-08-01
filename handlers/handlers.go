package handlers

import (
	"checkout-api/models"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	UserOrderHistory(id int) []*models.Order
	CreateUserCart(cart *models.CreateCartRequest) *models.Cart
	GetUserCart(userId int) *models.Cart
	UpdateItemQuantity(itemId int, req *models.UpdateItemQuantity) (*models.Cart, bool)
	DeleteItemFromCart(itemId int, req *models.DeleteItemFromCart) (*models.Cart, bool)
	IKeyExists(key string, requestHas string) (*models.PaymentResponse, bool, bool)
	DeleteIKey(key string)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{itemStore: itemStore}
}

func (handler *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	items := handler.itemStore.GetItems()
	writeJson(w, http.StatusOK, items)
}

func (handler *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/items/"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	writeJson(w, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var orderRequest models.CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&orderRequest)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	totalPrice := 0
	for i, lineItem := range orderRequest.LineItems {
		item := handler.itemStore.GetItem(lineItem.ItemID)
		if item == nil {
			http.Error(w, "not found", http.StatusBadRequest)
			return
		}
		orderRequest.LineItems[i].Price = item.Price
		linePrice := item.Price * lineItem.Quantity
		totalPrice += linePrice

	}

	if err := processPaymentWithRetry(); err != nil {
		http.Error(w, "payment failed", http.StatusPaymentRequired)
		return
	}

	order := handler.itemStore.CreateOrder(orderRequest.UserId, orderRequest.LineItems, totalPrice, "paid")

	writeJson(w, http.StatusOK, order)
}

func (handler *Handler) UserOrderHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	order := handler.itemStore.UserOrderHistory(id)
	if len(order) == 0 {
		http.Error(w, "no orders", http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusOK, order)
}

// HOMEWORK 2

func (handler *Handler) CreateUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateCartRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	existingCart := handler.itemStore.GetUserCart(req.UserId)
	if existingCart != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	for i, lineItem := range req.Items {
		item := handler.itemStore.GetItem(lineItem.ItemID)
		if item == nil {
			http.Error(w, "not found", http.StatusBadRequest)
			return
		}
		req.Items[i].Price = item.Price
	}

	cart := handler.itemStore.CreateUserCart(&req)
	writeJson(w, http.StatusCreated, cart)

}

func (handler *Handler) UpdateItemQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != "PATCH" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req models.UpdateItemQuantity
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if req.Quantity < 0 || req.Quantity > 400 {
		http.Error(w, "wrong item quantity", http.StatusBadRequest)
		return
	}

	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	cart, exists := handler.itemStore.UpdateItemQuantity(itemId, &req)
	if cart == nil && exists {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	if cart != nil && !exists {
		http.Error(w, "item not found", http.StatusNotFound)
	}

	writeJson(w, http.StatusOK, cart)
}

func (handler *Handler) DeleteItemFromCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	itemId, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	var req models.DeleteItemFromCart
	err = json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	cart, deleted := handler.itemStore.DeleteItemFromCart(itemId, &req)

	if cart == nil && deleted {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	if cart != nil && !deleted {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusNoContent, http.StatusNoContent)
}

func (handler *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userIdstr := r.Header.Get("X-User-ID")
	if userIdstr == "" {
		http.Error(w, "missing X-User-ID header", http.StatusBadRequest)
		return
	}
	userId, err := strconv.Atoi(userIdstr)
	if err != nil {
		http.Error(w, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userId)

	if cart == nil {
		writeJson(w, http.StatusOK, map[string]string{
			"id": "",
		})
		return
	}

	writeJson(w, http.StatusOK, map[string]string{
		"id": fmt.Sprintf("cart_%d", cart.ID),
	})

	writeJson(w, http.StatusOK, cart)
}

func (handler *Handler) SubmitOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	iKey := r.Header.Get("Idempotency-Key")
	if iKey == "" {
		http.Error(w, "missing Idempotency-Key", http.StatusBadRequest)
		return
	}

	var cart *models.PaymentRequest
	err := json.NewDecoder(r.Body).Decode(&cart)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	canonicalBody, err := json.Marshal(cart)
	if err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusInternalServerError),
			http.StatusInternalServerError,
		)
		return
	}

	hash := sha256.Sum256(canonicalBody)
	requestHash := hex.EncodeToString(hash[:])

	response, exists, conflict := handler.itemStore.IKeyExists(iKey, requestHash)

	if conflict {
		http.Error(w, "Idempotency-Key was already used with diff body", http.StatusConflict)
		return
	}

	if exists {
		writeJson(w, http.StatusCreated, response)
		return
	} else {
		if err := processPaymentWithRetry(); err != nil {
			handler.itemStore.DeleteIKey(iKey)
			http.Error(w, "payment failed", http.StatusPaymentRequired)
			return
		}
		response.UserId = cart.UserId
		response.Status = "SUCCESSFUL"

		writeJson(w, http.StatusOK, response)
	}
}

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json;")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
