package handlers

import (
	"net/http"
	"strconv"
)

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.itemStore.GetItems(r.Context())
	if err != nil {
		http.Error(w, "failed to load items", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	item, err := h.itemStore.GetItemByID(r.Context(), itemID)
	if err != nil {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}
