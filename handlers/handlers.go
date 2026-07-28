package handlers

import (
	"checkout-api/dto"
	"checkout-api/models"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

var allowedSort = map[string]bool{"": true, "id": true, "name": true, "price": true}

type ItemStore interface {
	GetItems(filter models.ItemFilter) []*models.Item
	GetItemById(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrderHistory(userID int) []*models.Order
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	query := request.URL.Query()
	sortBy := query.Get("sort")
	if !allowedSort[sortBy] {
		http.Error(writer, "sort must be one of: id, name, price", http.StatusBadRequest)
		return
	}

	items := handler.itemStore.GetItems(models.ItemFilter{
		Category: query.Get("category"),
		SortBy:   sortBy,
	})

	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	itemID, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		http.Error(writer, "Wrong Id", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItemById(itemID)
	if item == nil {
		http.Error(writer, "item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var body dto.CreateOrderRequest
	err := json.NewDecoder(request.Body).Decode(&body)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	if err := validate(body); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	totalPrice := 0
	lineItems := make([]models.LineItem, 0, len(body.Items))
	for _, lineItem := range body.Items {
		item := handler.itemStore.GetItemById(lineItem.ItemID)
		if item == nil {
			handler.itemStore.CreateOrder(body.UserID, lineItems, 0, "failed")
			http.Error(writer, fmt.Sprintf("item %d not found", lineItem.ItemID), http.StatusBadRequest)
			return
		}
		lineItems = append(lineItems, models.LineItem{
			ItemID:   lineItem.ItemID,
			Quantity: lineItem.Quantity,
			Price:    item.Price,
		})
		totalPrice += item.Price * lineItem.Quantity
	}

	if err := payWithRetry(totalPrice); err != nil {
		created := handler.itemStore.CreateOrder(body.UserID, lineItems, totalPrice, "failed")
		writeJson(writer, http.StatusBadGateway, created)
		return
	}

	created := handler.itemStore.CreateOrder(body.UserID, lineItems, totalPrice, "paid")
	writeJson(writer, http.StatusCreated, created)
}

func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userID, err := strconv.Atoi(request.PathValue("id"))
	if err != nil {
		http.Error(writer, "invalid user id", http.StatusBadRequest)
		return
	}
	orders := handler.itemStore.GetOrderHistory(userID)
	writeJson(writer, http.StatusOK, orders)
}

func validate(request dto.CreateOrderRequest) error {
	if request.UserID <= 0 {
		return errors.New("user_id must be positive")
	}
	if len(request.Items) == 0 {
		return errors.New("order must contain at least one item")
	}
	for _, item := range request.Items {
		if item.ItemID <= 0 {
			return errors.New("item_id must be positive")
		}
		if item.Quantity <= 0 {
			return fmt.Errorf("item %d: quantity must be positive", item.ItemID)
		}
	}
	return nil
}

func chargePayment(amount int) error {
	if rand.IntN(3) == 1 {
		return errors.New("cannot charge a payment")
	}
	return nil
}

const maxAttempts = 4

func payWithRetry(amount int) error {
	delay := 100 * time.Millisecond
	var err error

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		if err = chargePayment(amount); err == nil {
			return nil
		}
		if attempt < maxAttempts {
			time.Sleep(delay)
			delay *= 2
		}
	}
	return fmt.Errorf("payment failed after %d attempts: %w", maxAttempts, err)
}
