package handlers

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, totalPrice int, status string) (*models.Order, error)
	GetOrderHistory(ctx context.Context, userID int) ([]*models.Order, error)
	CreateCart(ctx context.Context, cart *models.Cart) (*models.Cart, error)
	GetCart(ctx context.Context, userID int) (*models.Cart, error)
	UpdateCartItem(ctx context.Context, userID, itemID, quantity int) (*models.Cart, error)
	DeleteCartItem(ctx context.Context, userID, itemID int) error
	DeleteCart(ctx context.Context, userID int) error
	GetIdempotentOrder(ctx context.Context, userID int, key string) (*models.Order, bool, error)
	SaveIdempotentOrder(ctx context.Context, userID int, key string, order *models.Order) error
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

func userIDFromHeader(r *http.Request) (int, error) {
	value := r.Header.Get("X-User-ID")
	if value == "" {
		return 0, errors.New("missing X-User-ID header")
	}

	userID, err := strconv.Atoi(value)
	if err != nil || userID <= 0 {
		return 0, errors.New("invalid X-User-ID header")
	}

	return userID, nil
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.itemStore.GetItems(r.Context())
	if err != nil {
		http.Error(w, "failed to load items", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	item, err := h.itemStore.GetItemByID(r.Context(), itemID)
	if err != nil {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var body CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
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
		item, err := h.itemStore.GetItemByID(r.Context(), lineItem.ItemID)
		if err != nil {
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
		http.Error(w, "payment failed", http.StatusPaymentRequired)
		return
	}

	created, err := h.itemStore.CreateOrder(r.Context(), userID, lineItems, totalPrice, "paid")
	if err != nil {
		http.Error(w, "failed to create order", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}
	orders, err := h.itemStore.GetOrderHistory(r.Context(), userID)
	if err != nil {
		http.Error(w, "failed to load orders", http.StatusInternalServerError)
		return
	}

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
	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if err := req.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cartItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		cartItems = append(cartItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	// The store fills in prices from the catalog and rejects an existing cart.
	created, err := h.itemStore.CreateCart(r.Context(), &models.Cart{
		UserID: userID,
		Items:  cartItems,
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cart, err := h.itemStore.GetCart(r.Context(), userID)
	if err != nil {
		emptyCart := &models.Cart{
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJSON(w, http.StatusOK, emptyCart)
		return
	}

	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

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

	updatedCart, err := h.itemStore.UpdateCartItem(r.Context(), userID, itemID, request.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, updatedCart)
}

func (h *Handler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	if err := h.itemStore.DeleteCartItem(r.Context(), userID, itemID); err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}

	userID, err := userIDFromHeader(r)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	previous, found, err := h.itemStore.GetIdempotentOrder(ctx, userID, key)
	if err != nil {
		http.Error(w, "failed to check idempotency key", http.StatusInternalServerError)
		return
	}
	if found {
		if previous == nil {
			http.Error(w, "payment failed", http.StatusPaymentRequired)
			return
		}
		writeJSON(w, http.StatusCreated, previous)
		return
	}

	cart, err := h.itemStore.GetCart(ctx, userID)
	if err != nil || len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}

	totalPrice := 0
	for i := range cart.Items {
		totalPrice += cart.Items[i].Price * cart.Items[i].Quantity
	}

	if err := payWithRetry(totalPrice); err != nil {
		h.itemStore.SaveIdempotentOrder(ctx, userID, key, nil)
		http.Error(w, "payment failed", http.StatusPaymentRequired)
		return
	}

	order, err := h.itemStore.CreateOrder(ctx, userID, cart.Items, totalPrice, "paid")
	if err != nil {
		http.Error(w, "failed to create order", http.StatusInternalServerError)
		return
	}

	h.itemStore.DeleteCart(ctx, userID)
	h.itemStore.SaveIdempotentOrder(ctx, userID, key, order)

	writeJSON(w, http.StatusCreated, order)
}
