package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(sort, category string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, status string) (*models.Order, error)
	GetOrderHistory(userId int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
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
	fmt.Println(">>> SERVERƏ YENİ HTTP SORĞUSU GƏLDİ <<<")
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	// caching
	writer.Header().Set("Cache-Control", "public, max-age=3600")

	// filtering and caching

	sortBy := request.URL.Query().Get("sort")
	category := request.URL.Query().Get("category")

	items := handler.itemStore.GetItems(category, sortBy)
	writeJson(writer, http.StatusOK, items)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return

	}
	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "Item not found", http.StatusNotFound)
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	var order models.Order
	err := json.NewDecoder(request.Body).Decode(&order)

	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	status := "paid"
	createdOrder, err := handler.itemStore.CreateOrder(order.UserID, order.Items, status)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}
	if createdOrder == nil {
		http.Error(writer, "not found", http.StatusBadRequest)
		return
	}
	writeJson(writer, http.StatusCreated, createdOrder)
}

func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	trimmedPath := strings.Trim(request.URL.Path, "/")
	parts := strings.Split(trimmedPath, "/")

	if len(parts) != 3 || parts[0] != "users" || parts[2] != "orders" {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	idStr, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	orders := handler.itemStore.GetOrderHistory(idStr)
	writeJson(writer, http.StatusOK, orders)
}
func (handler *Handler) GetUserCart(writer http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}
