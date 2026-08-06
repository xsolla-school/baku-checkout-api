package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency key not provided", http.StatusBadRequest)
		return
	}

	statusCode, cachedBody, err := h.service.CheckIdempotencyKey(r.Context(), userID, idempotencyKey)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if cachedBody != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write(cachedBody)
		return
	}

	createdOrder, err := h.service.CreateOrder(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	responseBody, err := json.Marshal(createdOrder)
	if err != nil {
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		return
	}

	if err := h.service.AddIdempotencyKey(r.Context(), userID, idempotencyKey, http.StatusCreated, responseBody); err != nil {
		log.Printf("failed to save idempotency key: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(responseBody)
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/orders/")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order, err := h.service.GetOrderByID(r.Context(), id)

	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, order)
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	userOrders, err := h.service.GetUserOrders(r.Context(), id)

	if err != nil {
		http.Error(w, "User order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, userOrders)
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	er := h.service.CancelOrder(r.Context(), id)

	if er != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return

	}

	writeJson(w, http.StatusOK, er)
}
