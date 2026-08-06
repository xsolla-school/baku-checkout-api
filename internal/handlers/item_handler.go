package handlers

import (
	"checkout-api/internal/models"
	"encoding/json"
	"net/http"
	"strconv"
)

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}
	var filterRequest models.FilterRequest
	queryParams := r.URL.Query()

	filterRequest.Category = queryParams.Get("category")
	filterRequest.Sort = queryParams.Get("sort")

	items, err := h.service.GetItems(r.Context(), filterRequest)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item, err := h.service.GetItemByID(r.Context(), id)

	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, item)
}

func (h *Handler) UpdateStock(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPatch {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var req models.UpdateStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	er := h.service.UpdateStock(r.Context(), id, req.Stock)
	if er != nil {
		http.Error(w, er.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusOK, "stock updated")
}
