package handlers

import (
	"checkout-api/middleware"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

func (handler *Handler) CartItems(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		handler.handleUpdateCartItem(w, r, itemID)
	case http.MethodDelete:
		handler.handleDeleteCartItem(w, r, itemID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (handler *Handler) handleUpdateCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: User context missing", http.StatusUnauthorized)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	updatedCart, statusCode, err := handler.itemStore.UpdateCartItem(userID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	writeJson(w, statusCode, updatedCart)
}

func (handler *Handler) handleDeleteCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: User context missing", http.StatusUnauthorized)
		return
	}

	statusCode, err := handler.itemStore.RemoveCartItem(userID, itemID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
func (handler *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.GetUserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: User context missing", http.StatusUnauthorized)
		return
	}

	cart, statusCode, err := handler.itemStore.GetUserCart(userID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	writeJson(w, statusCode, cart)
}
