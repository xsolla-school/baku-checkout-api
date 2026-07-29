package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	items := handler.itemStore.GetItems()
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItem(writer http.ResponseWriter, request *http.Request) {
	idStr := request.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
	}

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	item := handler.itemStore.GetItem(id)
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
	}

	var o struct {
		UserID int `json:"user_id"`
		Items  []struct {
			ItemID   int `json:"item_id"`
			Quantity int `json:"quantity"`
		} `json:"items"`
	}

	err := json.NewDecoder(request.Body).Decode(&o)

	fmt.Println(o)
	if err != nil {
		http.Error(writer, "Invalid request", http.StatusBadRequest)
		return
	}

	if request.Body == nil {
		http.Error(writer, "request body is not given", http.StatusBadRequest)
		return
	}

	if len(o.Items) == 0 {
		http.Error(writer, "order must contain at least one item", http.StatusBadRequest)
		return
	}

	totalPrice := 0
	var currentItems []models.LineItem

	for _, item := range o.Items {
		if item.Quantity < 0 {
			http.Error(writer, "item quantity cannot be less than 0", http.StatusBadRequest)
		}

		lineItem := handler.itemStore.GetItem(item.ItemID)
		if lineItem != nil {
			fmt.Println(lineItem.Price)
			linePrice := lineItem.Price * item.Quantity
			totalPrice += linePrice
			currentItems = append(currentItems, models.LineItem{
				ItemID:   item.ItemID,
				Quantity: item.Quantity,
				Price:    lineItem.Price,
			})
		} else {
			http.Error(writer, "Item not found!", http.StatusBadRequest)
		}
	}

	order := handler.itemStore.CreateOrder(o.UserID, currentItems, totalPrice, "created")
	writeJson(writer, http.StatusOK, order)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
