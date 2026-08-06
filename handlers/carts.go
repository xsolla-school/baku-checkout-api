package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := req.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cartItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		cartItems = append(cartItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
		})
	}

	// The store fills in prices from the catalog and rejects an existing cart.
	created, err := h.itemStore.CreateCart(r.Context(), &models.Cart{
		UserID: userID,
		Items:  cartItems,
	})
	if err != nil {
		writeError(w, http.StatusConflict, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, newCartResponse(created))
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	cart, err := h.itemStore.GetCart(r.Context(), userID)
	if err != nil {
		emptyCart := &models.Cart{
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJSON(w, http.StatusOK, newCartResponse(emptyCart))
		return
	}

	writeJSON(w, http.StatusOK, newCartResponse(cart))
}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	var request UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if err := request.Validate(); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}

	updatedCart, err := h.itemStore.UpdateCartItem(r.Context(), userID, itemID, request.Quantity)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, newCartResponse(updatedCart))
}

func (h *Handler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromHeader(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}

	if err := h.itemStore.DeleteCartItem(r.Context(), userID, itemID); err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
