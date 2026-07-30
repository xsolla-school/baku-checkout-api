package handlers

import (
	"bytes"
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"io"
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
	CreateItem(item *models.Item)
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserID(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error)
	DeleteCartItem(userID int, itemID int) (*models.Cart, bool, error)
	DeleteUserCart(userID int)
	GetIdempotencyRecord(key string) (*models.IdempotencyRecord, bool)
	SaveIdempotencyRecord(record *models.IdempotencyRecord)
}

type Handler struct {
	itemStore ItemStore
}

//handler for creating  an order

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	err := json.NewDecoder(request.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(writer, "invalid user id", http.StatusBadRequest)
		return
	}

	if len(req.ItemIDs) == 0 {
		http.Error(writer, "no items provided", http.StatusBadRequest)
		return
	}

	var lineItems []models.LineItem
	total := 0

	for _, itemReq := range req.ItemIDs {
		if itemReq.Quantity <= 0 {
			http.Error(writer, "invalid quantity for item id "+strconv.Itoa(itemReq.ItemID), http.StatusBadRequest)
			return
		}

		item := handler.itemStore.GetItem(itemReq.ItemID)
		if item == nil {
			http.Error(writer, "item not found with id "+strconv.Itoa(itemReq.ItemID), http.StatusNotFound)
			return
		}

		lineItem := models.LineItem{
			ItemID:   item.ID,
			Quantity: itemReq.Quantity,
			Price:    item.Price * itemReq.Quantity,
		}
		lineItems = append(lineItems, lineItem)

		total += item.Price * itemReq.Quantity
	}

	// if mock payment fails (which has an 80% success rate atm), return 402 Payment Required

	paymentResult, err := processMockPayment()
	if err != nil {
		writeJson(writer, http.StatusPaymentRequired, map[string]any{
			"error":   paymentResult.Error,
			"payment": paymentResult,
		})
		return
	}

	order := handler.itemStore.CreateOrder(req.UserID, lineItems, total, "pending")

	if paymentResult.Success {
		order.Status = "paid"
	}

	order = handler.itemStore.CreateOrder(req.UserID, lineItems, total, order.Status)

	writeJson(writer, http.StatusCreated, map[string]any{
		"order":   order,
		"payment": paymentResult,
	})
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

//handler for getting all items

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {

	category := request.URL.Query().Get("category")
	sortParam := request.URL.Query().Get("sort")

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	writer.Header().Set("Cache-Control", "public, max-age=60")
	items := handler.itemStore.GetItems()

	// filter items by provided category, case sensitive, will add normalization later

	if category != "" {
		filteredItems := make([]*models.Item, 0)
		for _, item := range items {
			if item.Category == category {
				filteredItems = append(filteredItems, item)
			}
		}
		items = filteredItems
	}

	// sort items by price

	switch sortParam {
	case "price_ascending":
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	case "price_descending":
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price > items[j].Price
		})
	}

	writeJson(writer, http.StatusOK, items)
}

func filterItemsByCategory(items []*models.Item, category string) []*models.Item {
	if category == "" {
		return items
	}

	filteredItems := make([]*models.Item, 0, len(items))
	for _, item := range items {
		if item.Category == category {
			filteredItems = append(filteredItems, item)
		}
	}

	return filteredItems
}

//handler for getting item by id

func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	// caching the response for 60 seconds
	writer.Header().Set("Cache-Control", "public, max-age=60")
	idStr := strings.TrimPrefix(request.URL.Path, "/items/")
	if idStr == "" || idStr == "/" {
		http.Error(writer, "invalid item id", http.StatusBadRequest)
		return
	}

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

//handler for getting user orders

func (handler *Handler) GetUserOrders(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	// caching the response for 60 seconds
	writer.Header().Set("Cache-Control", "public, max-age=60")

	path := strings.TrimPrefix(request.URL.Path, "/users/")
	parts := strings.Split(strings.Trim(path, "/"), "/")
	if len(parts) != 2 || parts[1] != "orders" {
		http.Error(writer, "invalid user orders path", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(parts[0])
	if err != nil || userID <= 0 {
		http.Error(writer, "invalid user id", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserID(userID)
	writeJson(writer, http.StatusOK, orders)
}

type CreateOrderRequest struct {
	UserID  int                     `json:"user_id"`
	ItemIDs []createLineItemRequest `json:"items"`
}

type createLineItemRequest struct {
	ItemID   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

func processMockPayment() (PaymentResult, error) {
	for attempts := 1; attempts <= 4; attempts++ {
		if rand.Intn(100) < 80 {
			return PaymentResult{
				Success:       true,
				TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
			}, nil
		}

		if attempts == 4 {
			break
		}

		// exponential retry, didn't quite understand bit shifting, so i used a simpler solution

		delay := 100 * (1 << (attempts - 1))
		time.Sleep(time.Duration(delay) * time.Millisecond)
	}

	return PaymentResult{
		Success: false,
		Error:   "payment failed after 4 attempts",
	}, fmt.Errorf("payment failed after 4 attempts")
}

type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

type CreateUserCartRequest struct {
	UserID  int                     `json:"user_id"`
	ItemIDs []createLineItemRequest `json:"items"`
}

//handler for creating a user cart and adding items to it, for POST /cart

func (handler *Handler) CreateUserCartandAddItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	err := json.NewDecoder(request.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.UserID <= 0 {
		http.Error(writer, "invalid user id", http.StatusBadRequest)
		return
	}

	if len(req.ItemIDs) == 0 {
		http.Error(writer, "empty cart cannot be created", http.StatusBadRequest)
		return
	}

	if handler.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(writer, "cart already exists for this user", http.StatusConflict)
		return
	}

	var cartItems []models.LineItem
	for _, itemReq := range req.ItemIDs {
		if itemReq.Quantity <= 0 {
			http.Error(writer, "invalid quantity for the item id "+strconv.Itoa(itemReq.ItemID), http.StatusBadRequest)
			return
		}

		storeItem := handler.itemStore.GetItem(itemReq.ItemID)
		if storeItem == nil {
			http.Error(writer, "item not found with id "+strconv.Itoa(itemReq.ItemID), http.StatusNotFound)
			return
		}

		lineItem := models.LineItem{
			ItemID:   storeItem.ID,
			Quantity: itemReq.Quantity,
			Price:    storeItem.Price * itemReq.Quantity,
		}
		cartItems = append(cartItems, lineItem)
	}

	userCart := &models.Cart{
		ID:     req.UserID, // userID should be unique for each cart
		UserID: req.UserID,
		Items:  cartItems,
	}

	handler.itemStore.CreateUserCart(userCart)
	writeJson(writer, http.StatusCreated, userCart)
}

//  handler for getting  cart by user id, for GET /cart?user_id={user_id}

func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userIDStr := request.URL.Query().Get("user_id")
	if userIDStr == "" {
		http.Error(writer, "user_id is required", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil || userID <= 0 {
		http.Error(writer, "invalid user id", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     0,
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}

// handler for PATCH /user/cart/items/{id}

type UpdateCartItemQuantityRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

func (handler *Handler) UpdateCartItemQuantity(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract the item ID string from the URL path: "/user/cart/items/1" -> "1"
	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, conversionError := strconv.Atoi(itemIDString)
	if conversionError != nil {
		http.Error(responseWriter, "Invalid item ID in URL path", http.StatusBadRequest)
		return
	}

	var requestBody UpdateCartItemQuantityRequest
	decodeError := json.NewDecoder(request.Body).Decode(&requestBody)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	// Rule: quantity <= 0 -> 400
	if requestBody.Quantity <= 0 {
		http.Error(responseWriter, "Quantity must be greater than zero", http.StatusBadRequest)
		return
	}

	updatedCart, updateError := handler.itemStore.UpdateCartItemQuantity(requestBody.UserID, itemID, requestBody.Quantity)
	if updateError != nil {
		http.Error(responseWriter, updateError.Error(), http.StatusNotFound)
		return
	}

	writeJson(responseWriter, http.StatusOK, updatedCart)
}

// handler for DELETE /user/cart/items/{id}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (handler *Handler) DeleteCartItem(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodDelete {
		http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDString := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, conversionError := strconv.Atoi(itemIDString)
	if conversionError != nil {
		http.Error(responseWriter, "Invalid item ID in the URL path", http.StatusBadRequest)
		return
	}

	var requestBody DeleteCartItemRequest
	decodeError := json.NewDecoder(request.Body).Decode(&requestBody)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	_, _, deleteError := handler.itemStore.DeleteCartItem(requestBody.UserID, itemID)
	if deleteError != nil {
		http.Error(responseWriter, deleteError.Error(), http.StatusNotFound)
		return
	}
	responseWriter.WriteHeader(http.StatusNoContent)
}

// handler for POST /user/orders with idempotency support

type CreateOrderFromUserCartRequest struct {
	UserID int `json:"user_id"`
}

func (handler *Handler) CreateUserOrder(responseWriter http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyHeaderValue := request.Header.Get("Idempotency-Key")
	if idempotencyHeaderValue == "" {
		http.Error(responseWriter, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	// read the request body bytes for processing + 409 check
	requestBodyBytes, readError := io.ReadAll(request.Body)
	if readError != nil {
		http.Error(responseWriter, "Unable to read request body", http.StatusBadRequest)
		return
	}

	// check if we have seen this Idempotency-Key before
	cachedRecord, isKeyFound := handler.itemStore.GetIdempotencyRecord(idempotencyHeaderValue)
	if isKeyFound {

		if time.Since(cachedRecord.CreatedAt) < 24*time.Hour {

			// optional task part : return 409 conflict if body is different
			if !bytes.Equal(cachedRecord.RequestBody, requestBodyBytes) {
				http.Error(responseWriter, "Idempotency-Key reused with a different request body", http.StatusConflict)
				return
			}

			responseWriter.Header().Set("Content-Type", "application/json")
			responseWriter.WriteHeader(cachedRecord.StatusCode)
			responseWriter.Write(cachedRecord.ResponseBody)
			return
		}
	}

	// decode
	var requestPayload CreateOrderFromUserCartRequest
	decodeError := json.Unmarshal(requestBodyBytes, &requestPayload)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	userCart := handler.itemStore.GetUserCart(requestPayload.UserID)
	if userCart == nil || len(userCart.Items) == 0 {
		http.Error(responseWriter, "Cart is empty or does not exist", http.StatusBadRequest)
		return
	}

	totalAmountInCents := 0
	for index := 0; index < len(userCart.Items); index++ {
		itemTotal := userCart.Items[index].Price * userCart.Items[index].Quantity
		totalAmountInCents += itemTotal
	}

	paymentResult, paymentError := processMockPayment()

	var statusCode int
	var responsePayload map[string]any

	if paymentError == nil && paymentResult.Success {
		order := handler.itemStore.CreateOrder(requestPayload.UserID, userCart.Items, totalAmountInCents, "paid")
		handler.itemStore.DeleteUserCart(requestPayload.UserID)

		statusCode = http.StatusCreated
		responsePayload = map[string]any{
			"order":   order,
			"payment": paymentResult,
		}
	} else {
		// if failed, still create an order with status "failed"
		order := handler.itemStore.CreateOrder(requestPayload.UserID, userCart.Items, totalAmountInCents, "failed")

		statusCode = http.StatusPaymentRequired
		responsePayload = map[string]any{
			"order":   order,
			"payment": paymentResult,
		}
	}

	// encode to bytes for caching
	responseBytes, _ := json.Marshal(responsePayload)

	// saving record into idempotency cache (24h)
	newIdempotencyRecord := &models.IdempotencyRecord{
		Key:          idempotencyHeaderValue,
		RequestBody:  requestBodyBytes,
		StatusCode:   statusCode,
		ResponseBody: responseBytes,
		CreatedAt:    time.Now(),
	}
	handler.itemStore.SaveIdempotencyRecord(newIdempotencyRecord)

	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)
	responseWriter.Write(responseBytes)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
