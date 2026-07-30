package handlers

import (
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

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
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
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	writer.Header().Set("Cache-Control", "public,max-age=60")
	items := handler.itemStore.GetItems()
	query := request.URL.Query()
	category := query.Get("category")
	sortBy := query.Get("sort")
	if category != "" {
		filtered := make([]*models.Item, 0)
		for _, item := range items {

			if item.Category == category {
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

func (handler *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var orderRequest CreateOrderRequest
	err := json.NewDecoder(r.Body).Decode(&orderRequest)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	var lines []models.LineItem
	total := 0

	for _, requestedItem := range orderRequest.Items {

		storeItem := handler.itemStore.GetItem(requestedItem.ItemID)

		if storeItem == nil {
			http.Error(w, "not found", http.StatusBadRequest)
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
		err := mockPayment()

		if err == nil {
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
	if request.Method != "GET" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	parts := strings.Split(request.URL.Path, "/")
	UserID, err := strconv.Atoi(parts[2])
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrders(UserID)
	writeJson(w, http.StatusOK, orders)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	if err := json.NewEncoder(writer).Encode(data); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

}
