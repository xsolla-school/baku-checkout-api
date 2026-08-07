package handler

import (
	"checkout-api/model"
	"net/http"
	"strconv"
	"strings"
)

type ItemStore interface {
	GetItems(category, sortBy string) []*model.Item
	GetItem(id int) *model.Item
}

type ItemHandler struct {
	itemStore ItemStore
}

func NewItemHandler(itemStore ItemStore) *ItemHandler {
	return &ItemHandler{
		itemStore: itemStore,
	}
}

func (handler *ItemHandler) GetItems(writer http.ResponseWriter, request *http.Request) {
	writer.Header().Set("Cache-Control", "public, max-age=60")

	category := request.URL.Query().Get("category")
	sortBy := request.URL.Query().Get("sort")

	items := handler.itemStore.GetItems(category, sortBy)

	writeJson(writer, http.StatusOK, items)
}

func (h *ItemHandler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := h.itemStore.GetItem(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, item)
}
