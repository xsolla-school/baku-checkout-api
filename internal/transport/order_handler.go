package transport

import (
	"bytes"
	"checkout-api/internal/jwt_validator"
	"checkout-api/internal/models"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"
)

// CreateOrder handles POST /orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	// idempotency check
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, `{"error":"missing_idempotency_key"}`, http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Try to atomically reserve the idempotency key BEFORE processing
	if !h.store.ReserveIdempotencyKey(r.Context(), idempotencyKey) {
		record := h.store.GetIdempotencyRecord(r.Context(), idempotencyKey)

		// If record is nil or ResponseCode is 0, another request is currently processing this key
		if record == nil || record.ResponseCode == 0 {
			http.Error(w, `{"error":"request_in_progress"}`, http.StatusConflict)
			return
		}

		// 409 Conflict if same key is used for a different payload
		if string(record.RequestBody) != string(bodyBytes) {
			http.Error(w, `{"error":"conflict_different_body"}`, http.StatusConflict)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.ResponseCode)
		w.Write(record.ResponseBody)
		return
	}

	// Restore body for decoding
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body format", http.StatusBadRequest)
		return
	}

	var requestedItems []models.LineItem
	for _, item := range req.LineItems {
		requestedItems = append(requestedItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	// Replace req.UserID with the secure context extraction
	userID, ok := jwt_validator.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: Identity lost", http.StatusUnauthorized)
		return
	}

	order, paymentResult, err := h.service.ProcessOrder(r.Context(), userID, requestedItems)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	code := http.StatusCreated
	if !paymentResult.Success {
		code = http.StatusPaymentRequired
	}

	respData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}

	respBytes, _ := json.Marshal(respData)

	// Save the successful or declined operation for 24h
	h.store.SaveIdempotencyRecord(r.Context(), idempotencyKey, &models.IdempotencyRecord{
		ResponseCode: code,
		ResponseBody: respBytes,
		RequestBody:  bodyBytes,
		CreatedAt:    time.Now(),
	})

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	w.Write(respBytes)
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, req *http.Request) {
	idStr := req.PathValue("id")
	urlUserID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	// Verify the URL matches the token!
	tokenUserID, _ := jwt_validator.UserIDFromContext(req.Context())
	if urlUserID != tokenUserID {
		http.Error(w, "Forbidden: You can only view your own orders", http.StatusForbidden)
		return
	}

	userOrders := h.store.GetOrdersByUserID(req.Context(), urlUserID)
	writeJSON(w, http.StatusOK, userOrders)
}
