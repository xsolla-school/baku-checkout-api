package handlers

import (
	"checkout-api/models"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	writer.Header().Set("Cache-Control", "public,max-age=60")
	items := handler.itemStore.GetItems()
	query := request.URL.Query()

	category := strings.ToLower(query.Get("category"))
	sortBy := query.Get("sort")

	if category != "" {
		filtered := make([]*models.Item, 0)
		for _, item := range items {
			if strings.ToLower(item.Category) == category {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "Item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
}
