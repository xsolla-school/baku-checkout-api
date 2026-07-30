package handlers

import (
	"checkout-api/models"
	"checkout-api/payment"
	"encoding/json"
	"fmt"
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
	GetUser(id int) *models.User
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUser(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItem(userID int, itemID int, quantity int) *models.Cart
	DeleteCartItem(userID int, itemID int)
	CreateOrderFromCart(cart *models.Cart, total int) *models.Order
	GetOrderByIdempotencyKey(key string) *models.IdempotencyRecord
	SaveIdempotencyKey(key string, request models.CreateOrderFromCartRequest, order *models.Order)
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
	query := request.URL.Query()
	category := query.Get("category")
	sortType := query.Get("sort")

	items := handler.itemStore.GetItems()

	if category != "" && category != "electronics" && category != "accessories" {
		http.Error(writer, "invalid category", http.StatusBadRequest)
		return
	}

	filteredItems := []*models.Item{}

	if category != "" {
		for _, item := range items {
			if item.Category == category {
				filteredItems = append(filteredItems, item)
			}
		}
		items = filteredItems
	}

	if sortType != "" && sortType != "price" && sortType != "alphabetic" {
		http.Error(writer, "invalid sort option", http.StatusBadRequest)
		return
	}
	if sortType == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}
	if sortType == "alphabetic" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Name < items[j].Name
		})
	}

	writer.Header().Set("Cache-Control", "max-age=86000, public")
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	idString := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	var requestBody models.CreateOrderRequest
	err := json.NewDecoder(request.Body).Decode(&requestBody)

	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	user := handler.itemStore.GetUser(requestBody.UserID)
	if user == nil {
		http.Error(writer, "user not found", http.StatusNotFound)
		return
	}

	if len(requestBody.Items) == 0 {
		http.Error(writer, "no item is selected", http.StatusBadRequest)
		return
	}
	var total int
	for _, item := range requestBody.Items {
		storeItem := handler.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, "Not Found", http.StatusBadRequest)
			return
		}
		total += storeItem.Price * item.Quantity
	}

	paymentErr := payment.ChargeWithRetry(total)
	if paymentErr != nil {
		http.Error(writer, "payment failed", http.StatusInternalServerError)
		return
	}

	createdOrder := handler.itemStore.CreateOrder(requestBody.UserID, requestBody.Items, total, "paid")

	writeJson(writer, http.StatusCreated, createdOrder)
}

func (handler *Handler) GetOrdersByUser(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	pathParts := strings.Split(strings.TrimPrefix(request.URL.Path, "/users/"), "/")
	if len(pathParts) != 2 || pathParts[1] != "orders" {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	userID, err := strconv.Atoi(pathParts[0])
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	user := handler.itemStore.GetUser(userID)
	if user == nil {
		http.Error(writer, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	orders := handler.itemStore.GetOrdersByUser(userID)

	writeJson(writer, http.StatusOK, orders)

}

func (handler *Handler) CreateUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var requestBody models.CreateUserCartRequest
	err := json.NewDecoder(request.Body).Decode(&requestBody)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	user := handler.itemStore.GetUser(requestBody.UserID)
	if user == nil {
		http.Error(writer, "user not found", http.StatusNotFound)
		return
	}
	if len(requestBody.Items) == 0 {
		http.Error(writer, "can't create empty cart", http.StatusBadRequest)
		return
	}
	cart := handler.itemStore.GetUserCart(requestBody.UserID)
	if cart != nil {
		http.Error(writer, "cart already exists", http.StatusConflict)
		return
	}
	cartItems := make([]models.LineItem, 0, len(requestBody.Items))
	for _, item := range requestBody.Items {
		storeItem := handler.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		cartItems = append(cartItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	newCart := &models.Cart{
		ID:           fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID:       requestBody.UserID,
		Items:        cartItems,
		LastActivity: time.Now(),
	}

	handler.itemStore.CreateUserCart(newCart)
	writeJson(writer, http.StatusCreated, newCart)
}

func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userIDstr := request.Header.Get("X-User-ID")
	if userIDstr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}
	userID, err := strconv.Atoi(userIDstr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}
	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}

func (handler *Handler) UpdateCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "PATCH" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	requestBody := models.UpdateCartItemRequest{}
	err := json.NewDecoder(request.Body).Decode(&requestBody)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if requestBody.Quantity <= 0 {
		http.Error(writer, "quantity should be greater than zero", http.StatusBadRequest)
		return
	}
	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDString)
	if err != nil {
		http.Error(writer, "invalid itemID", http.StatusBadRequest)
		return
	}
	userID := requestBody.UserID
	cart, status, message := handler.validateUserCart(userID)
	if cart == nil {
		http.Error(writer, message, status)
		return
	}
	if !handler.itemExistsInCart(cart, itemID) {
		http.Error(writer, "this item not found in cart", http.StatusNotFound)
		return
	}
	updatedCart := handler.itemStore.UpdateCartItem(
		requestBody.UserID,
		itemID,
		requestBody.Quantity,
	)
	if updatedCart == nil {
		http.Error(writer, "failed to update cart", http.StatusInternalServerError)
		return
	}
	writeJson(writer, http.StatusOK, updatedCart)
}

func (handler *Handler) DeleteCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "DELETE" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	requestBody := models.DeleteCartItemRequest{}
	err := json.NewDecoder(request.Body).Decode(&requestBody)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDString)
	if err != nil {
		http.Error(writer, "invalid itemID", http.StatusBadRequest)
		return
	}
	userID := requestBody.UserID
	cart, status, message := handler.validateUserCart(userID)
	if cart == nil {
		http.Error(writer, message, status)
		return
	}

	if !handler.itemExistsInCart(cart, itemID) {
		http.Error(writer, "this item not found in cart", http.StatusNotFound)
		return
	}

	handler.itemStore.DeleteCartItem(
		requestBody.UserID,
		itemID,
	)
	writer.WriteHeader(http.StatusNoContent)
}

func (handler *Handler) CreateOrderFromCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	var requestBody models.CreateOrderFromCartRequest

	err := json.NewDecoder(request.Body).Decode(&requestBody)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(writer, "missing idempotency key", http.StatusBadRequest)
		return
	}

	record := handler.itemStore.GetOrderByIdempotencyKey(idempotencyKey)
	if record != nil {
		if record.Request != requestBody {
			http.Error(writer, "idempotency key reused with different body", http.StatusConflict)
			return
		}
		writeJson(writer, http.StatusCreated, record.Order)
		return
	}

	cart, status, message := handler.validateUserCart(requestBody.UserID)
	if cart == nil {
		http.Error(writer, message, status)
		return
	}

	total := 0

	for _, item := range cart.Items {
		total += item.Price * item.Quantity
	}

	paymentErr := payment.ChargeWithRetry(total)

	if paymentErr != nil {
		http.Error(writer, "payment failed", http.StatusPaymentRequired)
		return
	}

	order := handler.itemStore.CreateOrderFromCart(cart, total)
	handler.itemStore.SaveIdempotencyKey(idempotencyKey, requestBody, order)
	writeJson(writer, http.StatusCreated, order)
}
