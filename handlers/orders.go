package handlers

import (
	"checkout-api/middleware"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"strings"
	"time"
)

func (handler *Handler) PlaceUserOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized access", http.StatusUnauthorized)
		return
	}
	idempotencyKey := strings.TrimSpace(r.Header.Get("Idempotency-Key"))
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	if cachedRecord := handler.itemStore.GetIdempotencyRecord(idempotencyKey); cachedRecord != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache-Hit", "true")
		w.WriteHeader(cachedRecord.StatusCode)
		w.Write(cachedRecord.ResponseBody)
		return
	}

	paymentSuccess := processPaymentWithRetries()
	if !paymentSuccess {
		errPayload := map[string]string{"error": "Payment failed"}
		bodyBytes, _ := json.Marshal(errPayload)

		handler.itemStore.SaveIdempotencyRecord(idempotencyKey, http.StatusPaymentRequired, bodyBytes)

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusPaymentRequired)
		w.Write(bodyBytes)
		return
	}

	order, statusCode, err := handler.itemStore.PlaceUserOrder(userID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	bodyBytes, err := json.Marshal(order)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	handler.itemStore.SaveIdempotencyRecord(idempotencyKey, http.StatusCreated, bodyBytes)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(bodyBytes)
}

func (handler *Handler) GetUserOrders(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(request.Context())
	if !ok || userID <= 0 {
		http.Error(w, "Unauthorized access", http.StatusUnauthorized)
		return
	}

	orders, statusCode, err := handler.itemStore.GetUserOrders(userID)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}
	writeJson(w, http.StatusOK, orders)
}

func processPaymentWithRetries() bool {
	delays := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
	}

	for i, delay := range delays {
		if err := mockPayment(); err == nil {
			return true
		}
		if i < len(delays)-1 {
			time.Sleep(delay)
		}
	}
	return false
}

func mockPayment() error {
	if rand.Intn(2) == 0 {
		return errors.New("payment failed")
	}
	return nil
}
