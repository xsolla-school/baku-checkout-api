package handlers

import (
	"net/http"
	"strconv"
)

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.itemStore.GetItems(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to load items")
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, newItemResponses(items))
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid item id")
		return
	}

	item, err := h.itemStore.GetItemByID(r.Context(), itemID)
	if err != nil {
		writeError(w, http.StatusNotFound, "item not found")
		return
	}

	writeJSON(w, http.StatusOK, newItemResponse(item))
}
