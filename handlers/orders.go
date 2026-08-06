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
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var body CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if err := body.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	totalPrice := 0
	lineItems := make([]models.LineItem, 0, len(body.Items))
	for _, lineItem := range body.Items {
		item, err := h.itemStore.GetItemByID(r.Context(), lineItem.ItemID)
		if err != nil {
			writeError(w, http.StatusBadRequest, fmt.Sprintf("item %d not found", lineItem.ItemID))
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
		writeError(w, http.StatusPaymentRequired, "payment failed")
		return
	}

	created, err := h.itemStore.CreateOrder(r.Context(), userID, lineItems, totalPrice, "paid")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	writeJSON(w, http.StatusCreated, newOrderResponse(created))
}

func (h *Handler) GetOrderHistory(w http.ResponseWriter, r *http.Request) {
	userID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return
	}

	orders, err := h.itemStore.GetOrderHistory(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load orders")
		return
	}

	writeJSON(w, http.StatusOK, newOrderResponses(orders))
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		writeError(w, http.StatusBadRequest, "missing Idempotency-Key header")
		return
	}

	userID, err := userIDFromHeader(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	ctx := r.Context()

	previous, found, err := h.itemStore.GetIdempotentOrder(ctx, userID, key)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to check idempotency key")
		return
	}
	if found {
		if previous == nil {
			writeError(w, http.StatusPaymentRequired, "payment failed")
			return
		}
		writeJSON(w, http.StatusCreated, newOrderResponse(previous))
		return
	}

	cart, err := h.itemStore.GetCart(ctx, userID)
	if err != nil || len(cart.Items) == 0 {
		writeError(w, http.StatusBadRequest, "cart is empty")
		return
	}

	totalPrice := 0
	for i := range cart.Items {
		totalPrice += cart.Items[i].Price * cart.Items[i].Quantity
	}

	if err := payWithRetry(totalPrice); err != nil {
		h.itemStore.SaveIdempotentOrder(ctx, userID, key, nil)
		writeError(w, http.StatusPaymentRequired, "payment failed")
		return
	}

	order, err := h.itemStore.CreateOrder(ctx, userID, cart.Items, totalPrice, "paid")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create order")
		return
	}

	h.itemStore.DeleteCart(ctx, userID)
	h.itemStore.SaveIdempotentOrder(ctx, userID, key, order)

	writeJSON(w, http.StatusCreated, newOrderResponse(order))
}
