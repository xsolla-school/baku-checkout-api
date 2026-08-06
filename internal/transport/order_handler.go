package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"time"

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

	record, err := h.idempotencyStore.GetIdempotencyRecord(r.Context(), idempotencyKey)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if record != nil {
		if time.Now().Before(record.Expiry) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(record.StatusCode)
			w.Write(record.Response)
			return
		}
	}

	order, paymentResult, err := h.orderService.CreateOrderFromCart(r.Context(), userID)
	if err != nil {
		switch {
		case errors.Is(err, services.ErrCartNotFound):
			writeJSON(w, http.StatusOK, map[string]string{"message": "no cart exists for this user"})
		case errors.Is(err, services.ErrCartEmpty):
			http.Error(w, "cart is empty", http.StatusBadRequest)
		case errors.Is(err, services.ErrItemNotFound), errors.Is(err, services.ErrInsufficientStock):
			http.Error(w, err.Error(), http.StatusBadRequest)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	responseBody, _ := json.Marshal(responseData)

	statusCode := http.StatusCreated
	if !paymentResult.Success {
		statusCode = http.StatusPaymentRequired
	}

	record = &models.IdempotencyRecord{
		Response:   responseBody,
		StatusCode: statusCode,
		Expiry:     time.Now().Add(24 * time.Hour),
	}

	if err := h.idempotencyStore.SaveIdempotencyRecord(r.Context(), idempotencyKey, record); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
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
			http.Error(w, "internal server error", http.StatusInternalServerError)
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
