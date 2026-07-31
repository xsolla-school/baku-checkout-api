package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

var allowedSort = map[string]bool{"": true, "id": true, "name": true, "price": true}

type ItemStore interface {
	GetItems(filter models.ItemFilter) []*models.Item
	GetItemByID(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrderHistory(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItem(userID, itemID, quantity int) (*models.Cart, error)
	DeleteCartItem(userID, itemID int) error
	DeleteCart(userID int)
	GetIdempotentOrder(userID int, key string) (*models.Order, bool)
	SaveIdempotentOrder(userID int, key string, order *models.Order)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

func writeJSON(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	sortBy := query.Get("sort")
	if !allowedSort[sortBy] {
		http.Error(w, "sort must be one of: id, name, price", http.StatusBadRequest)
		return
	}

	items := h.itemStore.GetItems(models.ItemFilter{
		Category: query.Get("category"),
		SortBy:   sortBy,
	})

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Wrong Id", http.StatusBadRequest)
		return
	}

	item := h.itemStore.GetItemByID(itemID)
	if item == nil {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var body CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if err := body.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	totalPrice := 0
	lineItems := make([]models.LineItem, 0, len(body.Items))
	for _, lineItem := range body.Items {
		item := h.itemStore.GetItemByID(lineItem.ItemID)
		if item == nil {
			http.Error(w, fmt.Sprintf("item %d not found", lineItem.ItemID), http.StatusBadRequest)
			return
		}
		lineItems = append(lineItems, models.LineItem{
			ItemID:   lineItem.ItemID,
			Quantity: lineItem.Quantity,
			Price:    item.Price,
		})
		totalPrice += item.Price * lineItem.Quantity
	}

	if err := payWithRetry(totalPrice); err != nil {
		http.Error(w, "payment failed", http.StatusBadGateway)
		return
	}

	created := h.itemStore.CreateOrder(body.UserID, lineItems, totalPrice, "paid")
	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	orders := h.itemStore.GetOrderHistory(userID)
	writeJSON(w, http.StatusOK, orders)
}

func chargePayment(amount int) error {
	if rand.IntN(3) == 1 {
		return errors.New("cannot charge a payment")
	}
	return nil
}

const maxAttempts = 4

func payWithRetry(amount int) error {
	delay := 100 * time.Millisecond
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = chargePayment(amount); err == nil {
			return nil
		}
		if attempt < maxAttempts {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return fmt.Errorf("payment failed after %d attempts: %w", maxAttempts, err)
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if h.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	cartItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := h.itemStore.GetItemByID(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		cartItems = append(cartItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: req.UserID,
		Items:  cartItems,
	}

	h.itemStore.CreateUserCart(userCart)
	writeJSON(w, http.StatusCreated, userCart)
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

	cart := h.itemStore.GetUserCart(userID)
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

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	var request UpdateCartItemRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := request.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	updatedCart, err := h.itemStore.UpdateCartItem(request.UserID, itemID, request.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, updatedCart)
}

func (h *Handler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	var request DeleteCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if err := request.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	err = h.itemStore.DeleteCartItem(request.UserID, itemID)
	writeJSON(w, http.StatusNoContent, err)
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}

	var request PlaceOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := request.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if order, found := h.itemStore.GetIdempotentOrder(request.UserID, key); found {
		if order == nil {
			http.Error(w, "payment failed", http.StatusPaymentRequired)
			return
		}
		writeJSON(w, http.StatusCreated, order)
		return
	}

	cart := h.itemStore.GetUserCart(request.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}

	totalPrice := 0
	for i := range cart.Items {
		totalPrice += cart.Items[i].Price * cart.Items[i].Quantity
	}

	if err := payWithRetry(totalPrice); err != nil {
		h.itemStore.SaveIdempotentOrder(request.UserID, key, nil)
		http.Error(w, "payment failed", http.StatusPaymentRequired)
		return
	}

	order := h.itemStore.CreateOrder(request.UserID, cart.Items, totalPrice, "paid")
	h.itemStore.DeleteCart(request.UserID)
	h.itemStore.SaveIdempotentOrder(request.UserID, key, order)

	writeJSON(w, http.StatusCreated, order)
}
