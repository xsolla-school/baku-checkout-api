package handlers

import (
	"bytes"
	"checkout-api/models"
	"encoding/json"
	"errors"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	UpdateCartItem(userID int, itemID int, quantity int) (*models.Cart, int, error)
	RemoveCartItem(userID int, itemID int) (int, error)
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrders(userID int) []*models.Order
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (handler *Handler) CartItems(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil || idStr == "" {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodPatch:
		handler.handleUpdateCartItem(w, r, itemID)
	case http.MethodDelete:
		handler.handleDeleteCartItem(w, r, itemID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func (handler *Handler) handleUpdateCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	updatedCart, statusCode, err := handler.itemStore.UpdateCartItem(req.UserID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	writeJson(w, http.StatusOK, updatedCart)
}

func (handler *Handler) handleDeleteCartItem(w http.ResponseWriter, r *http.Request, itemID int) {
	var req DeleteCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	statusCode, err := handler.itemStore.RemoveCartItem(req.UserID, itemID)
	if err != nil {
		http.Error(w, err.Error(), statusCode)
		return
	}

	// Success → 204 No Content
	w.WriteHeader(http.StatusNoContent)
}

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

func (handler *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var orderRequest CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&orderRequest)
	if err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if len(orderRequest.Items) == 0 {
		http.Error(w, "Order must contain at least one item", http.StatusBadRequest)
		return
	}

	var lines []models.LineItem
	total := 0

	for _, requestedItem := range orderRequest.Items {
		if requestedItem.Quantity <= 0 {
			http.Error(w, "Quantity must be greater than zero", http.StatusBadRequest)
			return
		}

		storeItem := handler.itemStore.GetItem(requestedItem.ItemID)
		if storeItem == nil {
			http.Error(w, "Item not found", http.StatusBadRequest)
			return
		}

		if storeItem.StockSize < requestedItem.Quantity {
			http.Error(w, "Insufficient stock", http.StatusBadRequest)
			return
		}

		lineItem := models.LineItem{
			ItemID:   storeItem.ID,
			Quantity: requestedItem.Quantity,
			Price:    storeItem.Price,
		}

		lines = append(lines, lineItem)
		total += storeItem.Price * requestedItem.Quantity
	}

	paymentSuccess := false
	delays := []time.Duration{
		100 * time.Millisecond,
		200 * time.Millisecond,
		400 * time.Millisecond,
	}

	for i, delay := range delays {
		if err := mockPayment(); err == nil {
			paymentSuccess = true
			break
		}

		if i < len(delays)-1 {
			time.Sleep(delay)
		}
	}

	if !paymentSuccess {
		http.Error(w, "Payment failed", http.StatusInternalServerError)
		return
	}

	order := handler.itemStore.CreateOrder(
		orderRequest.UserID,
		lines,
		total,
		"paid",
	)
	writeJson(w, http.StatusCreated, order)
}

func mockPayment() error {
	if rand.Intn(2) == 0 {
		return errors.New("payment failed")
	}
	return nil
}

func (handler *Handler) History(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.Error(w, "User ID required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(w, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrders(userID)
	if orders == nil {
		orders = []*models.Order{}
	}

	writeJson(w, http.StatusOK, orders)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	writer.Write(buf.Bytes())
}
