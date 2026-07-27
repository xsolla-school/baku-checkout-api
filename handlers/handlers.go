package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItemByID(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem) (*models.Order, error)
	GetOrderByID(id int) *models.Order
	GetUserOrders(userID int) []*models.Order
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}
	items := h.itemStore.GetItems()
	writeJson(w, http.StatusOK, items)
}

func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := h.itemStore.GetItemByID(id)

	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
	}
	writeJson(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "order must contain at least one item", http.StatusBadRequest)
		return
	}

	createdOrder, err := h.itemStore.CreateOrder(req.UserID, req.Items)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusCreated, createdOrder)
}

func (h *Handler) GetOrderByID(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/orders/")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order := h.itemStore.GetOrderByID(id)

	if order == nil {
		http.Error(w, "Order not found", http.StatusNotFound)
	}

	writeJson(w, http.StatusOK, order)
}

func (h *Handler) GetUserOrders(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	userOrders := h.itemStore.GetUserOrders(id)

	if userOrders == nil {
		http.Error(w, "User order not found", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, userOrders)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
