package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) (*models.Item, error)
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetUserOrders(id int) ([]*models.LineItem, error)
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
	queryParams := request.URL.Query()
	sortBy := queryParams.Get("sort")
	orderBy := queryParams.Get("order")
	filterBy := queryParams.Get("category")

	if sortBy == "" {
		sortBy = "id"
	}
	if orderBy == "" {
		orderBy = "asc"
	}
	items := handler.itemStore.GetItems()
	var sItems []*models.Item
	for _, item := range items {
		if filterBy != "" && filterBy != item.Category {
			continue
		}
		sItems = append(sItems, item)
	}

	//sort.slice
	slices.SortFunc(sItems, func(a, b *models.Item) int {
		var comparison int
		switch sortBy {
		case "price":
			comparison = a.Price - b.Price
		case "name":
			comparison = strings.Compare(a.Name, b.Name)
		default:
			comparison = a.ID - b.ID
		}
		if orderBy == "desc" {
			return -comparison
		}
		return comparison
	})
	writeJson(writer, http.StatusOK, sItems)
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

	item, err2 := handler.itemStore.GetItem(id)
	if err2 != nil {
		http.Error(writer, "Item not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)

}

type CreateOrderItem struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
	Price    int `json:"price"`
}

type CreateOrderRequest struct {
	UserID           int               `json:"user_id"`
	CreateOrderItems []CreateOrderItem `json:"items"`
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var createOrderRequest CreateOrderRequest

	decoder := json.NewDecoder(request.Body)
	if err := decoder.Decode(&createOrderRequest); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}
	err := createOrderRequest.Validate()
	if err != nil {
		http.Error(writer, fmt.Sprintf("Validation error: %s", err.Error()), http.StatusBadRequest)
		return
	}
	items := createOrderRequest.CreateOrderItems
	var total int
	var lineItems []models.LineItem
	for _, item := range items {
		itemID := item.ItemID
		gotItem, err := handler.itemStore.GetItem(itemID)
		if err == nil {
			if gotItem.StockSize < item.Quantity {
				http.Error(writer, "insufficient item count", http.StatusBadRequest)
				return
			}
			gotItem.StockSize--
		} else {
			http.Error(writer, "such item not found", http.StatusBadRequest)
			return
		}
		quantity := item.Quantity
		price := item.Price
		lineItem := models.LineItem{ItemID: itemID, Quantity: quantity, Price: price}
		total += quantity * price
		lineItems = append(lineItems, lineItem)
	}
	userID := createOrderRequest.UserID
	order := handler.itemStore.CreateOrder(userID, lineItems, total, "paid")
	writeJson(writer, http.StatusCreated, order)

}

func (handler *Handler) GetUserOrders(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	//userIDStr := request.PathValue("userID")
	path := strings.TrimPrefix(request.URL.Path, "/users/")
	path = strings.TrimSuffix(path, "/orders")
	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(writer, "Invalid user id", http.StatusBadRequest)
		return
	}
	orders, err := handler.itemStore.GetUserOrders(userID)
	if err != nil {
		http.Error(writer, "User not found", http.StatusBadRequest)
		return
	}
	writeJson(writer, http.StatusOK, orders)

}

func (handler *Handler) createLineItems(items *[]CreateOrderItem) (*[]models.LineItem, int) {
	var total int
	var lineItems []models.LineItem
	for _, item := range *items {
		itemID := item.ItemID
		quantity := item.Quantity
		price := item.Price
		lineItem := models.LineItem{ItemID: itemID, Quantity: quantity, Price: price}
		total += quantity * price
		lineItems = append(lineItems, lineItem)
	}
	return &lineItems, total
}

func (createOrderItem CreateOrderItem) Validate() error {
	var errs []string
	if createOrderItem.ItemID < 0 {
		errs = append(errs, "ItemID must be positive")
	}
	if createOrderItem.Price < 0 {
		errs = append(errs, "Price must be positive")
	}
	if createOrderItem.Quantity < 0 {
		errs = append(errs, "Quantity must be positive")
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, ";"))
	}
	return nil
}

func (createOrderRequest CreateOrderRequest) Validate() error {
	var errs []string
	if createOrderRequest.UserID < 0 {
		errs = append(errs, "UserID must be positive")
	}
	for _, item := range createOrderRequest.CreateOrderItems {
		if err := item.Validate(); err != nil {
			errs = append(errs, fmt.Sprintf("items: %s", err))
		}
	}
	if len(errs) > 0 {
		return errors.New(strings.Join(errs, ";"))
	}
	return nil
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "public, max-age=3600")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
