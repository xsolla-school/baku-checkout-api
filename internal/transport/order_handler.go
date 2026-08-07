package handlers

import (
	"encoding/json"
	"errors"
	"net/http"

	"checkout-api/internal/models"
	"checkout-api/internal/services"
)

func (h *Handler) CreateOrderFromCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := userIDFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	result, err := h.orderService.CreateOrderFromCartWithIdempotency(r.Context(), userID, idempotencyKey)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCartNotFound):
			http.Error(w, err.Error(), http.StatusOK)
		case errors.Is(err, services.ErrCartEmpty):
			http.Error(w, err.Error(), http.StatusBadRequest)
		case errors.Is(err, services.ErrItemNotFound), errors.Is(err, services.ErrInsufficientStock):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(result.StatusCode)
	w.Write(result.ResponseBody)
}

// CreateOrder handles POST /orders and creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, err := userIDFromContext(r.Context())
	if err != nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	items := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	order, paymentResult, err := h.orderService.CreateOrder(r.Context(), userID, items)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrItemNotFound), errors.Is(err, services.ErrNoItems), errors.Is(err, services.ErrInsufficientStock):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
		return
	}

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
