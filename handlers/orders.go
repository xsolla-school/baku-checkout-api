package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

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
