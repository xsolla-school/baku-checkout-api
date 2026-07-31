package handlers

import (
	"checkout-api/models"
	"encoding/json"
	"fmt"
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
	CreateUser(id int, name string, age int) *models.User
	GetUser(id int) *models.User
	GetUsersOrders(userid int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	DeleteUserCart(userID int)
	GetIdempotency(key string) *models.IdempotencyRecord
	SaveIdempotency(record *models.IdempotencyRecord)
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

	writer.Header().Set("Cache-Control", "public, max-age=60")
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	items := handler.itemStore.GetItems()
	query := request.URL.Query()
	categoryFiltering := query.Get("category")
	sortBy := query.Get("sort")

	if categoryFiltering != "" {
		filteredItems := make([]*models.Item, 0)
		for _, item := range items {
			if strings.EqualFold(categoryFiltering, item.Category) {
				filteredItems = append(filteredItems, item)
			}

		}
		items = filteredItems
	}
	if sortBy != "" {
		sortedItems := make([]*models.Item, len(items))
		copy(sortedItems, items)
		switch sortBy {
		case "price":
			sort.Slice(sortedItems, func(i, j int) bool {
				return sortedItems[i].Price < sortedItems[j].Price
			})

		case "-price":
			sort.Slice(sortedItems, func(i, j int) bool {
				return sortedItems[i].Price > sortedItems[j].Price
			})

		case "name":
			sort.Slice(sortedItems, func(i, j int) bool {
				return strings.ToLower(sortedItems[i].Name) < strings.ToLower(sortedItems[j].Name)
			})

		}
		items = sortedItems
	}
	writeJson(writer, http.StatusOK, items)

}

func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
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

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionId string `json:"transaction_id"`
	Error         string `json:"error"`
}

func MockPayment(payment int) PaymentResult {
	if rand.Float32() < 0.5 {
		return PaymentResult{
			Success: false,
			Error:   "Payment gateway timeout (transient error)",
		}
	}

	if payment > 0 && payment < 1000000 {
		return PaymentResult{
			Success:       true,
			TransactionId: fmt.Sprintf("Time: %d", time.Now().UnixNano()),
		}
	}

	return PaymentResult{
		Success: false,
		Error:   "Payment Declined",
	}
}

func (handler *Handler) CreateOrder(w http.ResponseWriter, req *http.Request) {
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	key := req.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(
			w,
			"missing Idempotency-Key",
			400,
		)
		return
	}
	old := handler.itemStore.GetIdempotency(key)

	if old != nil {

		writeJson(
			w,
			old.StatusCode,
			old.Response,
		)

		return
	}

	var createOrderReq CreateOrderRequest

	err := json.NewDecoder(req.Body).Decode(&createOrderReq)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if createOrderReq.UserID <= 0 || len(createOrderReq.Items) == 0 {
		http.Error(w, "Invalid parameters", http.StatusBadRequest)
		return
	}

	var lineItems []models.LineItem
	var totalPrice int
	var status string
	for _, item := range createOrderReq.Items {
		product := handler.itemStore.GetItem(item.ItemID)
		if product == nil {
			http.Error(w, "Item not found", http.StatusBadRequest)
			return
		}

		if item.Quantity <= 0 || item.Quantity > product.StockSize {
			http.Error(w, "Invalid quantity for item ID ", http.StatusBadRequest)
			return
		}

		lineItem := models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    product.Price,
		}
		lineItems = append(lineItems, lineItem)
		totalPrice += product.Price * item.Quantity
	}

	paymentResult := MockPayment(totalPrice)
	var response map[string]any
	var statusCode int

	if !paymentResult.Success {
		status = "failed"
	}

	order := handler.itemStore.CreateOrder(createOrderReq.UserID, lineItems, totalPrice, status)
	if paymentResult.Success {
		response = map[string]any{
			"order":   order,
			"payment": paymentResult,
		}
		statusCode = http.StatusCreated
		handler.itemStore.DeleteUserCart(createOrderReq.UserID)

	} else {
		response = map[string]any{
			"order":   order,
			"payment": paymentResult,
		}
		statusCode = http.StatusPaymentRequired
	}
	handler.itemStore.SaveIdempotency(
		&models.IdempotencyRecord{
			Key:        key,
			Response:   response,
			StatusCode: statusCode,
			CreatedAt:  time.Now(),
		},
	)
	writeJson(w, statusCode, response)

}

type CreateUserRequest struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

func (handler *Handler) CreateUser(w http.ResponseWriter, req *http.Request) {

	var userRequest CreateUserRequest
	if req.Method != http.MethodPost {
		http.Error(w, "Method not allowed ", http.StatusBadRequest)
		return
	}

	err := json.NewDecoder(req.Body).Decode(&userRequest)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if userRequest.ID <= 0 {
		http.Error(w, "Invalid parameters", http.StatusBadRequest)
		return
	}

	existUser := handler.itemStore.GetUser(userRequest.ID)
	if existUser != nil {
		http.Error(w, "User exists", http.StatusBadRequest)
		return
	}

	user := handler.itemStore.CreateUser(userRequest.ID, userRequest.Name, userRequest.Age)
	writeJson(w, http.StatusCreated, user)

}

func (handler *Handler) GetUserByID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(request.URL.Path, "/users/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid User ID", http.StatusBadRequest)
		return
	}

	user := handler.itemStore.GetUser(id)
	if user == nil {
		http.Error(writer, "User not found", http.StatusNotFound)
		return
	}

	writeJson(writer, http.StatusOK, user)

}

func (handler *Handler) GetOrdersByUserid(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := request.PathValue("id")
	userID, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetUsersOrders(userID)
	writeJson(writer, http.StatusOK, orders)
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if h.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	existUser := h.itemStore.GetUser(req.UserID)

	if existUser == nil {
		http.Error(w, "User does not exist", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := h.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:     fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID: req.UserID,
		Items:  orderItems,
	}

	h.itemStore.CreateUserCart(userCart)
	writeJson(w, http.StatusCreated, userCart)
}

func (h *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(w, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(w, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	user := h.itemStore.GetUser(userID)

	if user == nil {
		http.Error(w, "User does not exist", http.StatusBadRequest)
		return
	}
	cart := h.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			UserID: user.ID,
			Items:  []models.LineItem{},
		}
		writeJson(w, http.StatusOK, emptyCart)
		return
	}

	writeJson(w, http.StatusOK, cart)
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (h *Handler) UpdateCartItemQuantity(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}
	var req UpdateCartItemRequest
	err = json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 && req.Quantity > 400 {
		http.Error(w, "quantity must be greater than zero and less than 400", http.StatusBadRequest)
		return
	}

	cart := h.itemStore.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}
	found := false
	for i := range cart.Items {

		if cart.Items[i].ItemID == itemID {

			cart.Items[i].Quantity = req.Quantity
			found = true
			break
		}
	}
	if !found {
		http.Error(w, "item not found in cart", http.StatusNotFound)
		return
	}

	h.itemStore.CreateUserCart(cart)
	writeJson(w, http.StatusOK, cart)
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (h *Handler) DeleteCartItem(w http.ResponseWriter, r *http.Request) {

	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	itemIDStr := strings.TrimPrefix(r.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)

	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	var req DeleteCartItemRequest

	err = json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}
	cart := h.itemStore.GetUserCart(req.UserID)

	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	found := false
	newItems := make([]models.LineItem, 0)
	for _, item := range cart.Items {

		if item.ItemID == itemID {
			found = true
			continue
		}

		newItems = append(newItems, item)
	}
	if !found {
		http.Error(w, "item not found in cart", http.StatusNotFound)
		return
	}
	if len(newItems) == 0 {
		h.itemStore.DeleteUserCart(req.UserID)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	cart.Items = newItems
	h.itemStore.CreateUserCart(cart)
	w.WriteHeader(http.StatusNoContent)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
