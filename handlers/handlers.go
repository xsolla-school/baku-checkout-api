package handlers

import (
	"bytes"
	"checkout-api/models"
	"cmp"
	"encoding/json"
	"math/rand"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItemsByCategory(category string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status models.OrderStatus) *models.Order
	GetOrdersByUserId(userID int) []*models.Order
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
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	writer.Header().Set("Cache-Control", "public, max-age=300")

	category := request.URL.Query().Get("category")
	sort := request.URL.Query().Get("sort")

	var items []*models.Item
	if category != "" {
		items = handler.itemStore.GetItemsByCategory(category)
	} else {
		items = handler.itemStore.GetItems()
	}

	switch sort {
	case "price":
		slices.SortFunc(items, func(a, b *models.Item) int {
			return cmp.Compare(b.Price, a.Price)
		})
		// add smth else in the future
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
	if err != nil {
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

type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var orderPayload CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&orderPayload); err != nil {
		http.Error(writer, "Invalid order payload", http.StatusBadRequest)
		return
	}

	lineItems := make([]models.LineItem, 0, len(orderPayload.Items))
	var total int
	for _, rawItem := range orderPayload.Items {
		item := handler.itemStore.GetItem(rawItem.ItemID)

		if item == nil {
			http.Error(writer, "Item not found", http.StatusBadRequest)
			return
		}

		if rawItem.Quantity < 1 {
			http.Error(writer, "Invalid quantity", http.StatusBadRequest)
			return
		}

		if item.StockSize < rawItem.Quantity {
			http.Error(writer, "Insufficient stock", http.StatusConflict)
			return
		}

		price := item.Price * rawItem.Quantity
		lineItems = append(lineItems, models.LineItem{
			ItemID:   rawItem.ItemID,
			Quantity: rawItem.Quantity,
			Price:    price,
		})
		total += price
	}

	const (
		maxRetries     = 3
		initialBackoff = 100 * time.Millisecond
	)

	status := models.OrderStatusFailed
	backoff := initialBackoff
	for attempt := 0; attempt < maxRetries; attempt++ {
		if makeMockPayment() {
			status = models.OrderStatusPaid
			break
		}
		if attempt < maxRetries-1 {
			time.Sleep(backoff)
			backoff *= 2
		}
	}

	if status == models.OrderStatusPaid {
		for _, rawItem := range orderPayload.Items {
			item := handler.itemStore.GetItem(rawItem.ItemID)
			item.StockSize -= rawItem.Quantity
		}
	}

	order := handler.itemStore.CreateOrder(orderPayload.UserID, lineItems, total, status)

	if status == models.OrderStatusPaid {
		writeJson(writer, http.StatusCreated, order)
	} else {
		writeJson(writer, http.StatusPaymentRequired, order)
	}
}

func (handler *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	parts := strings.Split(strings.Trim(request.URL.Path, "/"), "/")
	if len(parts) != 3 || parts[0] != "users" || parts[2] != "orders" {
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	idStr := parts[1]
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(writer, "Invalid id", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserId(id)
	writeJson(writer, http.StatusOK, orders)
}

func makeMockPayment() bool {
	return rand.Float64() < 0.50
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(data); err != nil {
		http.Error(writer, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	writer.Write(buf.Bytes())
}
