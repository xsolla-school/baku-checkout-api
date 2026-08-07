package handler

import (
	"encoding/json"
	"net/http"
)

type OrderStore interface {
	CreateOrder(key string, req CreateOrderRequest) (map[string]any, int, error)
}

type OrderHandler struct {
	orderStore OrderStore
}

func NewOrderHandler(orderStore OrderStore) *OrderHandler {
	return &OrderHandler{
		orderStore: orderStore,
	}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(w, "missing Idempotency-Key", http.StatusBadRequest)
		return
	}

	var reqBody CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&reqBody); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	response, statusCode, err := h.orderStore.CreateOrder(key, reqBody)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	writeJson(w, statusCode, response)
}
