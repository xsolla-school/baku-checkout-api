package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"net/http"
)

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (handler *Handler) validateUserCart(userID int) (*models.Cart, int, string) {
	if handler.itemStore.GetUser(userID) == nil {
		return nil, http.StatusNotFound, "user not found"
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		return nil, http.StatusConflict, "cart does not exist"
	}

	if len(cart.Items) == 0 {
		return nil, http.StatusBadRequest, "no items found in cart"
	}

	return cart, http.StatusOK, ""
}

func (handler *Handler) itemExistsInCart(cart *models.Cart, itemID int) bool {
	for _, item := range cart.Items {
		if item.ItemID == itemID {
			return true
		}
	}
	return false
}
