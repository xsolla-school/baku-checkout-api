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
	GetUserOrders(id int) []*models.LineItem
	CreateUserCart(cart *models.Cart)
	GetUserCart(id int) *models.Cart
	UpdateQuantityOfCartItem(userID int, itemID int, quantity int) (*models.Cart, int)
	RemoveItemFromCart(userID int, itemID int) int
	PlaceOrder(key string, userID int) *models.Cart
	CheckIdempotencyKey(key string) int
	GetCachedData(key string) *models.Cart
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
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

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type UpdateQuantityOfCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type RemoveItemFromCartRequest struct {
	UserID int `json:"user_id"`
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
	var sortedItems []*models.Item
	for _, item := range items {
		if filterBy != "" && filterBy != item.Category {
			continue
		}
		sortedItems = append(sortedItems, item)
	}

	slices.SortFunc(sortedItems, func(a, b *models.Item) int {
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
	writeJson(writer, http.StatusOK, sortedItems)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	itemID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(itemID)
	if item == nil {
		http.Error(writer, fmt.Sprintf("Item not found with ID %d", itemID), http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, item)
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
		gotItem := handler.itemStore.GetItem(itemID)
		if gotItem != nil {
			if gotItem.StockSize < item.Quantity {
				http.Error(writer, "insufficient item count", http.StatusBadRequest)
				return
			}
			gotItem.StockSize -= item.Quantity
		} else {
			http.Error(writer, fmt.Sprintf("Item not found with ID %d", itemID), http.StatusBadRequest)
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

	path := strings.TrimPrefix(request.URL.Path, "/users/")
	path = strings.TrimSuffix(path, "/orders")
	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(writer, "Invalid user id", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetUserOrders(userID)
	if orders == nil {
		http.Error(writer, "User not found", http.StatusBadRequest)
		return
	}

	writeJson(writer, http.StatusOK, orders)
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

func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := request.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "Missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "Invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		http.Error(writer, fmt.Sprintf("Cart not found with userID %d", userID), http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}

func (handler *Handler) CreateUserCartAndAddItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	if handler.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(writer, "Cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(writer, "Cannot create an empty cart", http.StatusBadRequest)
		return
	}

	var totalPrice int
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := handler.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("Item not found with ID %d", item.ItemID), http.StatusBadRequest)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
		totalPrice += item.Quantity * storeItem.Price
	}

	userCart := &models.Cart{
		ID:        fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID:    req.UserID,
		Items:     orderItems,
		Total:     totalPrice,
		UpdatedAt: time.Now(),
	}

	handler.itemStore.CreateUserCart(userCart)

	writeJson(writer, http.StatusCreated, userCart)
}

func (handler *Handler) UpdateQuantityOfCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(writer, "Method not allowed", http.StatusBadRequest)
		return
	}
	itemIDStr := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(writer, "Invalid path variable", http.StatusBadRequest)
		return
	}
	var updateQuantityRequest UpdateQuantityOfCartItemRequest
	decoder := json.NewDecoder(request.Body)
	if err := decoder.Decode(&updateQuantityRequest); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
	}
	userID := updateQuantityRequest.UserID
	quantity := updateQuantityRequest.Quantity

	cart, condition := handler.itemStore.UpdateQuantityOfCartItem(userID, itemID, quantity)
	switch condition {
	case 0:
		http.Error(writer, fmt.Sprintf("Cart not found with userID %d", userID), http.StatusNotFound)
		return
	case 1:
		http.Error(writer, fmt.Sprintf("Item not found with userID %d", itemID), http.StatusNotFound)
		return
	case 2:
		writeJson(writer, http.StatusOK, cart)
	}
}

func (handler *Handler) RemoveItemFromCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodDelete {
		http.Error(writer, "Method not allowed", http.StatusBadRequest)
		return
	}

	itemIDStr := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(writer, "Invalid path variable", http.StatusBadRequest)
		return
	}

	var removeItemFromCartRequest RemoveItemFromCartRequest
	decoder := json.NewDecoder(request.Body)
	if err := decoder.Decode(&removeItemFromCartRequest); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := removeItemFromCartRequest.UserID
	switch handler.itemStore.RemoveItemFromCart(userID, itemID) {
	case 0:
		http.Error(writer, fmt.Sprintf("User not found with userID %d", userID), http.StatusNotFound)
		return
	case 1:
		http.Error(writer, fmt.Sprintf("Item not found with itemID %d", itemID), http.StatusNotFound)
		return
	case 2:
		writeJson(writer, http.StatusNoContent, nil)
	}
}

func (handler *Handler) PlaceOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusBadRequest)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(writer, "Missing Idempotency-Key header", http.StatusBadRequest)
		return
	}

	var placeOrderRequest RemoveItemFromCartRequest
	decoder := json.NewDecoder(request.Body)
	if err := decoder.Decode(&placeOrderRequest); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	userID := placeOrderRequest.UserID
	keyCondition := handler.itemStore.CheckIdempotencyKey(idempotencyKey)
	switch keyCondition {
	case 0, 1:
		placedOrder := handler.itemStore.PlaceOrder(idempotencyKey, userID)
		if placedOrder == nil {
			http.Error(writer, fmt.Sprintf("Cart not found with itemID %d", userID), http.StatusNotFound)
			return
		}
		writeJson(writer, http.StatusCreated, placedOrder)
	case 2:
		body := handler.itemStore.GetCachedData(idempotencyKey)
		if body.UserID != userID {
			http.Error(writer, "Conflict is appeared between request bodies", http.StatusConflict)
			return
		}
		writeJson(writer, http.StatusAlreadyReported, body)
	}
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.Header().Set("Cache-Control", "public, max-age=3600")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
