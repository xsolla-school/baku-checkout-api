package handlers

import (
	"checkout-api/models"
	"net/http"
	"strconv"
)

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	userID, err := userIDFromContext(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	req, ok := decodeJSON[CreateUserCartRequest](w, r)
	if !ok {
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
	userID, err := userIDFromContext(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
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
	userID, err := userIDFromContext(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
		return
	}

	request, ok := decodeJSON[UpdateCartItemRequest](w, r)
	if !ok {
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
	userID, err := userIDFromContext(r.Context())
	if err != nil {
		writeError(w, http.StatusUnauthorized, err.Error())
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
