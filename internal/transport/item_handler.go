package transport

import (
	"net/http"
	"sort"
	"strconv"
)

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.GetItems(r.Context())
	if err != nil {
		http.Error(w, "Failed to fetch items from database", http.StatusInternalServerError)
		return
	}

	query := r.URL.Query()
	sortBy := query.Get("sort")

	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	w.Header().Set("Cache-Control", "public, max-age=60")
	writeJSON(w, http.StatusOK, items)
}

// GetItemByID handles GET /items/{id} — returns a single item.
func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := h.store.GetItem(r.Context(), id)
	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, item)
}
