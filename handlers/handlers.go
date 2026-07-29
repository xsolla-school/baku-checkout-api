package handlers

import (
	"checkout-api/dto"
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(category string, sortBy string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(req dto.CreateOrderRequest) (*models.Order, error)
	GetOrdersByUserID(userID int) []*models.Order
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

	log.Println("GetItems called")

	query := request.URL.Query()
	category := query.Get("category")
	sortBy := query.Get("sort")

	writer.Header().Set("Cache-Control", "public, max-age=60") // HTTP caching for 60 sec

	items := handler.itemStore.GetItems(category, sortBy)
	writeJson(writer, http.StatusOK, items)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	url := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(url)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, http.StatusText(http.StatusNotFound),
			http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	var req dto.CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid JSON", http.StatusBadRequest)
		return
	}

	_, err := handler.itemStore.CreateOrder(req)
	if err != nil {
		if err.Error() == "item not found" {
			http.Error(writer, "not found", http.StatusBadRequest)
			return
		}

		http.Error(writer, fmt.Errorf("%s: %w", http.StatusText(http.StatusInternalServerError), err).Error(), http.StatusInternalServerError)
		return
	}

	writeJson(writer, http.StatusCreated, struct {
		Status string `json:"status"`
	}{
		Status: "paid",
	})
}

func (handler *Handler) GetOrdersByUserID(writer http.ResponseWriter, request *http.Request) {
	// id := request.PathValue("id") //! go 1.22+

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(request.URL.Path, "/users/")
	parts := strings.Split(path, "/")
	log.Println(parts)
	if len(parts) != 2 || parts[1] != "orders" {
		http.NotFound(writer, request)
		return
	}

	userId, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserID(userId)
	writeJson(writer, http.StatusOK, orders)
}
