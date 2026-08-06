package handlers

import (
	"checkout-api/config"
	"checkout-api/internal/models"
	"checkout-api/internal/service"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Store interface {
	GetItems(ctx context.Context, filterRequest models.FilterRequest) ([]*models.Item, error)
	GetItemByID(ctx context.Context, id int) (*models.Item, error)
	CreateCart(ctx context.Context, userID int, cartItems []models.CartItem) (*models.Cart, error)
	DeleteCart(ctx context.Context, userID int) error
	CreateOrder(ctx context.Context, userID int) (*models.Order, error)
	UpdateCartItems(ctx context.Context, userID int, itemID int, quantity int) ([]models.CartItem, error)
	GetOrderByID(ctx context.Context, id int) (*models.Order, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	GetUserOrders(ctx context.Context, userID int) ([]*models.Order, error)
	CancelOrder(ctx context.Context, orderId int) error
	UpdateStock(ctx context.Context, id int, stock int) error
	CheckIdempotencyKey(ctx context.Context, userID int, key string) (int, []byte, error)
	AddIdempotencyKey(ctx context.Context, userID int, key string, statusCode int, body []byte) error
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	CreateUser(ctx context.Context, user *models.User) error
}

type Handler struct {
	service *service.Service
	cfg     *config.Config
}

func NewHandler(service *service.Service, cfg *config.Config) *Handler {
	return &Handler{
		service: service,
		cfg:     cfg,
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

func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency key not provided", http.StatusBadRequest)
		return
	}

	statusCode, cachedBody, err := h.service.CheckIdempotencyKey(r.Context(), userID, idempotencyKey)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	if cachedBody != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(statusCode)
		w.Write(cachedBody)
		return
	}

	createdOrder, err := h.service.CreateOrder(r.Context(), userID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	responseBody, err := json.Marshal(createdOrder)
	if err != nil {
		http.Error(w, "Failed to parse response", http.StatusInternalServerError)
		return
	}

	if err := h.service.AddIdempotencyKey(r.Context(), userID, idempotencyKey, http.StatusCreated, responseBody); err != nil {
		log.Printf("failed to save idempotency key: %v", err)
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	w.Write(responseBody)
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

	order, err := h.service.GetOrderByID(r.Context(), id)

	if err != nil {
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

	userOrders, err := h.service.GetUserOrders(r.Context(), id)

	if err != nil {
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

	er := h.service.CancelOrder(r.Context(), id)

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

	er := h.service.UpdateStock(r.Context(), id, req.Stock)
	if er != nil {
		http.Error(w, er.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusOK, "stock updated")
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

	cart, err := h.service.CreateCart(r.Context(), req.UserID, req.CartItems)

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

	cart, err := h.service.GetUserCart(r.Context(), id)

	if err != nil {
		http.Error(w, "Cart not found", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, cart)
}

func (h *Handler) UpdateCartItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch && r.Method != http.MethodPut {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.Header.Get("X-User-Id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	var req models.CartItem
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	updatedCart, err := h.service.UpdateCartItems(r.Context(), userID, req.ItemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(updatedCart)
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

	err = h.service.DeleteCart(r.Context(), id)

	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	writeJson(w, http.StatusNoContent, map[string]string{"message": "deleted"})
}

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Add("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
