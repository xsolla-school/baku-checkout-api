package transport

import (
	"checkout-api/internal/jwt_validator"
	"checkout-api/internal/models"
	"checkout-api/internal/services"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	var requestedItems []models.LineItem
	for _, item := range req.Items {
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

	cart, err := h.cartService.CreateCart(r.Context(), userID, requestedItems)
	if err != nil {
		if err == services.ErrCartExists {
			http.Error(w, err.Error(), http.StatusConflict) // 409 Conflict
			return
		}
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 Bad Request
		return
	}

	writeJSON(w, http.StatusCreated, cart)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	userID, _ := jwt_validator.UserIDFromContext(r.Context())

	cart := h.store.GetUserCart(r.Context(), userID)
	if cart == nil {
		writeJSON(w, http.StatusOK, CartResponse{UserID: userID, Items: []CartItemResponse{}})
		return
	}

	var responseItems []CartItemResponse
	for _, item := range cart.Items {
		responseItems = append(responseItems, CartItemResponse{
			ID:       item.ItemID,
			Price:    item.Price,
			Quantity: item.Quantity,
		})
	}

	writeJSON(w, http.StatusOK, CartResponse{
		UserID: userID,
		Items:  responseItems,
	})
}

func (h *Handler) PatchUserCartItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req UpsertCartItemRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	// Extract the secure ID
	userID, ok := jwt_validator.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: Identity lost", http.StatusUnauthorized)
		return
	}

	updatedCart, err := h.store.UpdateCartItemQuantity(r.Context(), userID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, updatedCart)
}

func (h *Handler) DeleteUserCartItem(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	// Extract the secure ID
	userID, ok := jwt_validator.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "Unauthorized: Identity lost", http.StatusUnauthorized)
		return
	}

	_, err = h.store.RemoveCartItem(r.Context(), userID, itemID)

	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
