package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"checkout-api/dto"
	"checkout-api/models"
)

type ItemStore interface {
	GetItems(category string, sortBy string) []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(req dto.CreateOrderRequest) (*models.Order, error)
	GetOrdersByUserID(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	DeleteUserCart(userID int)
	GetIdempotencyResponse(key string) *models.IdempotencyRecord
	SetIdempotencyResponse(key string, statusCode int, data map[string]string, requestBody []byte)
	LockIdempotencyKey(key string)
	UnlockIdempotencyKey(key string)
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

	log.Println("GetItems called")

	query := request.URL.Query()
	category := query.Get("category")
	sortBy := query.Get("sort")

	writer.Header().Set("Cache-Control", "public, max-age=60") // HTTP caching for 60 sec

	items := handler.itemStore.GetItems(category, sortBy)
	writeJson(writer, http.StatusOK, items)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode) // status codes are to be in a header
	json.NewEncoder(writer).Encode(data)
}

func (handler *Handler) GetItemByID(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	url := strings.TrimPrefix(request.URL.Path, "/items/")
	id, err := strconv.Atoi(url)
	if err != nil {
		http.Error(writer, http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(id)
	if item == nil {
		http.Error(writer, http.StatusText(http.StatusNotFound),
			http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(writer, "missing Idempotency-Key header", http.StatusBadRequest)
		return
	}

	// compare idempotency keys and request bodies
	bodyBytes, err := io.ReadAll(request.Body) //? reads the stream into bodyBytes (request.Body gets consumed/emptied)
	if err != nil {
		http.Error(writer, "cannot read body", http.StatusBadRequest)
		return
	}
	//? recreating a new stream for request.Body so that json.NewDecoder can read it again. (returning the consumed body from bodyBytes)
	//? Then, wrap it into NopCloser, so that its type becomes io.ReadCloser, which request.Body requires
	request.Body = io.NopCloser(bytes.NewReader(bodyBytes)) 

	// if the process takes long enough (time.Sleep below to simulate) these locks will wait until the first request with idemkey finishes
	handler.itemStore.LockIdempotencyKey(idempotencyKey)
	defer handler.itemStore.UnlockIdempotencyKey(idempotencyKey)

	if cached := handler.itemStore.GetIdempotencyResponse(idempotencyKey); cached != nil {
		// better to compare raw bytes over strings or map/struct
		if !bytes.Equal(bodyBytes, cached.RequestBody) {
			http.Error(writer, "idempotency key mismatch: different request body", http.StatusConflict)
			return
		}
		log.Println("returning cached response (idempotency)...")
		writeJson(writer, cached.StatusCode, cached.Data)
		return
	}

	// todo: idempotency trespassed, fix it (edit: fixed above)
	time.Sleep(3 * time.Second)

	var req dto.CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid JSON", http.StatusBadRequest)
		return
	}

	_, err = handler.itemStore.CreateOrder(req)
	if err != nil {
		if err.Error() == "item not found" {
			http.Error(writer, "not found", http.StatusBadRequest)
			return
		}

		data := map[string]string{"error": "payment failed"}
		handler.itemStore.SetIdempotencyResponse(idempotencyKey, http.StatusPaymentRequired, data, bodyBytes)
		writeJson(writer, http.StatusPaymentRequired, data)
		return
	}

	handler.itemStore.DeleteUserCart(req.UserID)
	data := map[string]string{"status": "paid"}
	handler.itemStore.SetIdempotencyResponse(idempotencyKey, http.StatusCreated, data, bodyBytes)
	writeJson(writer, http.StatusCreated, data)
}

func (handler *Handler) GetOrdersByUserID(writer http.ResponseWriter, request *http.Request) {
	// id := request.PathValue("id") //! go 1.22+

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(request.URL.Path, "/users/") // {id}/orders
	parts := strings.Split(path, "/")                       // {id}, orders
	if len(parts) != 2 || parts[1] != "orders" {
		http.NotFound(writer, request)
		return
	}

	userId, err := strconv.Atoi(parts[0])
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserID(userId)
	writeJson(writer, http.StatusOK, orders)
}

// /user/cart handlers
func (handler *Handler) CreateUserCartAndAddItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	var req dto.CreateUserCartRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if handler.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(writer, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(writer, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := handler.itemStore.GetItem(item.ItemID)
		if storeItem == nil {
			http.Error(writer, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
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

	handler.itemStore.CreateUserCart(userCart)
	writeJson(writer, http.StatusCreated, userCart)
}

func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	userIDStr := request.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "", //? no ID is passed because it's not stored anywhere, it's solely for response body
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(writer, http.StatusOK, emptyCart)
		return
	}

	writeJson(writer, http.StatusOK, cart)
}

// /user/cart/items/{id} handlers
func (handler *Handler) UpdateUserCartItemsQuantity(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "PATCH" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	// user verification
	userIDStr := request.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	// cart
	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		http.Error(writer, "cart does not exist", http.StatusBadRequest)
		return
	}

	// request body
	var req struct {
		Quantity int `json:"quantity"`
	}
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(writer, "invalid quantity", http.StatusBadRequest)
		return
	}

	// item ID
	itemID, err := strconv.Atoi(strings.TrimPrefix(request.URL.Path, "/user/cart/items/"))
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(itemID)
	if item == nil {
		http.Error(writer, fmt.Sprintf("Item %d not found", itemID), http.StatusBadRequest)
		return
	}

	// change quantity
	var found bool
	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items[i].Quantity = req.Quantity
			found = true
			break
		}
	}
	if !found {
		cart.Items = append(cart.Items, models.LineItem{
			ItemID:   itemID,
			Quantity: req.Quantity,
			Price:    item.Price,
		})
	}

	writeJson(writer, http.StatusCreated, cart)
}

func (handler *Handler) DeleteUserCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "DELETE" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	// user verification
	userIDStr := request.Header.Get("X-User-ID")
	if userIDStr == "" {
		http.Error(writer, "missing X-User-ID header", http.StatusBadRequest)
		return
	}

	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		http.Error(writer, "invalid X-User-ID header", http.StatusBadRequest)
		return
	}

	// cart
	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		http.Error(writer, "cart does not exist", http.StatusBadRequest)
		return
	}

	// item ID
	itemID, err := strconv.Atoi(strings.TrimPrefix(request.URL.Path, "/user/cart/items/"))
	if err != nil {
		http.Error(writer, "invalid item ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(itemID)
	if item == nil {
		http.Error(writer, fmt.Sprintf("Item %d not found", itemID), http.StatusBadRequest)
		return
	}

	// change quantity
	var found bool
	for i := range cart.Items {
		if cart.Items[i].ItemID == itemID {
			cart.Items = slices.Delete(cart.Items, i, i+1) // delete for slices
			found = true
			break
		}
	}
	if !found {
		http.Error(writer, fmt.Sprintf("Item %d is not in cart", itemID), http.StatusBadRequest)
		return
	}

	writeJson(writer, http.StatusNoContent, cart)
}
