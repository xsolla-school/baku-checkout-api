package handlers

import (
	"checkout-api/dto"
	"checkout-api/models"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []*models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(userId int) []*models.Order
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
	items := handler.itemStore.GetItems()
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, "item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
}
func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var requestBody dto.CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&requestBody); err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	err := isRequestValid(requestBody)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	//fmt.Println(requestBody)

	for _, item := range requestBody.Items {
		storedItem := handler.itemStore.GetItem(item.ItemID)
		if storedItem == nil {
			http.Error(writer, "item not found", http.StatusBadRequest)
			return
		}

		item.Price = storedItem.Price
	}

	//fmt.Println(requestBody.Items[1].Price)

	orderTotalPrice := orderTotalPriceCalc(requestBody.Items)

	order := handler.itemStore.CreateOrder(requestBody.UserID, requestBody.Items, orderTotalPrice, "paid")
	writeJson(writer, http.StatusCreated, order)
}

func isRequestValid(requestBody dto.CreateOrderRequest) error {
	if requestBody.UserID <= 0 {
		return errors.New("invalid user id")
	}
	if len(requestBody.Items) < 1 {
		return errors.New("items must have at least 1 item")
	}

	for _, item := range requestBody.Items {
		if item.Quantity <= 0 {
			return errors.New("invalid quantity")
		}
		if item.ItemID <= 0 {
			return errors.New("invalid item id")
		}
	}

	return nil
}

func orderTotalPriceCalc(items []*models.LineItem) int {
	total := 0
	for _, lineItem := range items {
		total += lineItem.Quantity * lineItem.Price
	}
	return total
}

func (handler *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {

	userIDStr := request.PathValue("id")
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	userOrders := handler.itemStore.GetOrdersByUserId(userID)
	if len(userOrders) == 0 || userOrders == nil {
		http.Error(writer, "user not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, userOrders)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
