package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type ItemStore interface {
	GetItems(filterRequest models.FilterRequest) []*models.Item
	GetItemByID(id int) *models.Item
	CreateCart(createCartRequest models.CreateCartRequest) (models.Cart, error)
	CreateOrder(userID int, items []models.LineItem) (*models.Order, error)
	GetOrderByID(id int) *models.Order
	GetUserOrders(userID int) []*models.Order
	CancelOrder(orderId int) error
	UpdateStock(id int, stock int) error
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
	var filterRequest models.FilterRequest
	queryParams := r.URL.Query()

	filterRequest.Category = queryParams.Get("category")
	filterRequest.Sort = queryParams.Get("sort")

	items := h.itemStore.GetItems(filterRequest)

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

	item := h.itemStore.GetItemByID(id)

	if item == nil {
		http.Error(w, "Item not found", http.StatusNotFound)
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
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

	w.Header().Set("Cache-Control", "private, max-age=5")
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

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, userOrders)
}

func (h *Handler) CancelOrder(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.PathValue("id")

	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	er := h.itemStore.CancelOrder(id)

	if er != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return

	}

	writeJson(w, http.StatusOK, er)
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

	er := h.itemStore.UpdateStock(id, req.Stock)
	if er != nil {
		return
	}

	writeJson(w, http.StatusOK, er)
}

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
