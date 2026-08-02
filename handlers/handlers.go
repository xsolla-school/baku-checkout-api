package handlers

import (
	"checkout-api/models"
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Store interface {
	GetItems(ctx context.Context, filterRequest models.FilterRequest) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error)
	DeleteCart(userID int)
	CreateOrder(ctx context.Context, userID int) (*models.Order, error)
	UpdateCartItems(userID int, itemID int, quantity int) (*models.Cart, error)
	GetOrderByID(id int) *models.Order
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	GetUserOrders(userID int) []*models.Order
	CancelOrder(orderId int) error
	UpdateStock(id int, stock int) error
	CheckIdempotencyKey(key string) *models.Order
	AddIdempotencyKey(key string, order *models.Order)
}

type Handler struct {
	store Store
}

func NewHandler(s Store) *Handler {
	return &Handler{
		store: s,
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

	items, err := h.store.GetItems(r.Context(), filterRequest)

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

	item, err := h.store.GetItemByID(r.Context(), id)

	if err != nil {
		http.Error(w, "Item not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Cache-Control", "private, max-age=5")
	writeJson(w, http.StatusOK, item)
}

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {

	// eyni ik gonderende order yaradildi, user id e gore check olunmalidi

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency key not provided", http.StatusBadRequest)
		return
	}

	existOrder := h.store.CheckIdempotencyKey(idempotencyKey)

	if existOrder != nil {

		writeJson(w, http.StatusCreated, existOrder)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	createdOrder, err := h.store.CreateOrder(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	h.store.AddIdempotencyKey(idempotencyKey, createdOrder)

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

	order := h.store.GetOrderByID(id)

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

	userOrders := h.store.GetUserOrders(id)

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

	er := h.store.CancelOrder(id)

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

	er := h.store.UpdateStock(id, req.Stock)
	if er != nil {
		return
	}

	writeJson(w, http.StatusOK, er)
}

func (h *Handler) CreateCart(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var req models.Cart
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cart, err := h.store.CreateCart(r.Context(), req.UserID, req.CartItems)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJson(w, http.StatusOK, cart)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodGet {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid cart ID", http.StatusBadRequest)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), id)

	if err != nil {
		http.Error(w, "Cart not found", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, cart)
}

func (h *Handler) UpdateCartItems(w http.ResponseWriter, r *http.Request) {

	// itemi 0 lamaq olmur

	if r.Method != http.MethodPatch {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid cart ID", http.StatusBadRequest)
		return
	}

	var req models.CartItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	items, err := h.store.UpdateCartItems(id, req.ItemID, req.Quantity)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusOK, items)
}

func (h *Handler) DeleteCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}
	idStr := r.Header.Get("X-User-Id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	h.store.DeleteCart(id)
	writeJson(w, http.StatusNoContent, map[string]string{"message": "deleted"})
}

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
