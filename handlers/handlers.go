package handlers

import (
	"checkout-api/models"
	"checkout-api/store"
	"encoding/json"
	"errors"
	"io"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
	"golang.org/x/crypto/bcrypt"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type SignupRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (handler *Handler) Signup(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req SignupRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Username == "" || req.Password == "" {
		http.Error(writer, "Username and password are required", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(writer, "Failed to process password", http.StatusInternalServerError)
		return
	}

	user, err := handler.store.CreateUser(req.Username, string(hash))
	if err != nil {
		http.Error(writer, "Username already taken", http.StatusConflict)
		return
	}

	writeJson(writer, http.StatusCreated, user)
}

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetUserOrders(userID int) []*models.Order
}

type PaymentFunc func() error

type Handler struct {
	itemStore   ItemStore
	store       *store.Store
	PaymentFunc PaymentFunc
}

// structs CacheEntry and HandlerWithCache for Exercise 4
type CacheEntry struct {
	Data      []*models.Item
	Timestamp time.Time
}

type HandlerWithCache struct {
	Handler
	cache    map[string]CacheEntry
	cacheTTL time.Duration
}

//! EXERCISE 4: Constructor for HandlerWithCache
func NewHandlerWithCache(itemStore ItemStore, cacheTTL time.Duration) *HandlerWithCache {
	s, _ := itemStore.(*store.Store)
	return &HandlerWithCache{
		Handler: Handler{
			itemStore: itemStore,
			store:     s,
			PaymentFunc: func() error {
				return processPaymentWithRetry(3, 100*time.Millisecond)
			},
		},
		cache:    make(map[string]CacheEntry),
		cacheTTL: cacheTTL,
	}
}

func NewHandler(itemStore ItemStore) *Handler {
	s, _ := itemStore.(*store.Store)
	return &Handler{
		itemStore: itemStore,
		store:     s,
		PaymentFunc: func() error {
			return processPaymentWithRetry(3, 100*time.Millisecond)
		},
	}
}

//! EXERCISE 4: GetItems with Query Parameters, Sorting & Caching
func (handler *HandlerWithCache) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	//here we are getting query params
	query := request.URL.Query()
	category := query.Get("category")
	sortOrder := query.Get("sort")

	cacheKey := category + ":" + sortOrder

	entry, found := handler.cache[cacheKey]

	writer.Header().Set("Cache-Control", "public, max-age=60")
	if found && time.Since(entry.Timestamp) < handler.cacheTTL {
		writeJson(writer, http.StatusOK, entry.Data)
		return
	}

	rawItems := handler.itemStore.GetItems()

	items := make([]*models.Item, len(rawItems))
	copy(items, rawItems)

	// here is filtering by given category
	if category != "" && !strings.EqualFold(category, "all") {
		filtered := []*models.Item{}
		for _, item := range items {
			if strings.EqualFold(item.Category, category) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	// sorting by price as it also were asked in query params
	if sortOrder == "price" || sortOrder == "price_asc" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	} else if sortOrder == "price_desc" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price > items[j].Price
		})
	}

	if handler.cache == nil {
		handler.cache = make(map[string]CacheEntry)
		//we need to update cache 
	}
	handler.cache[cacheKey] = CacheEntry{
		Data:      items,
		Timestamp: time.Now(),
	}

	writeJson(writer, http.StatusOK, items)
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

//! EXERCISE 2
func (handler *Handler) GetUserOrders(writer http.ResponseWriter, request *http.Request) { //this functions is for Exercise 2
	//The aim of this func is to return all orders by named user while checking errors
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	path := strings.TrimPrefix(request.URL.Path, "/")
	parts := strings.Split(path, "/")
	//This part is for checkig route
	if len(parts) != 3 || parts[0] != "users" || parts[2] != "orders" {
		http.Error(writer, "Invalid URL format", http.StatusBadRequest)
		return
	}

	UserID, err := strconv.Atoi(parts[1])
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetUserOrders(UserID) // for this handler look at store.go
	writeJson(writer, http.StatusOK, orders)
}

// this is mock test that makes fail continuation for ex3
func mockPayment() error {
	if rand.Float32() < 0.5 {
		return errors.New("payment gateway timeout")
	}
	return nil
}

//! EXERCISE 3
func processPaymentWithRetry(maxRetries int, initialDelay time.Duration) error {
	delay := initialDelay

	for attempt := 1; attempt <= maxRetries; attempt++ {
		err := mockPayment()
		if err == nil {
			return nil // Success!
		}

		// If this was our final attempt, give up and return the error
		if attempt == maxRetries {
			return err
		}

		time.Sleep(delay)
		delay *= 2
	}

	return errors.New("payment failed after maximum retries")
}

//! EXERCISE 1 and 3
func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) { // this func is for exercise 1
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var reqst CreateOrderRequest
	err := json.NewDecoder(request.Body).Decode(&reqst)
	if err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}
	lineItems := []models.LineItem{}
	total := 0

	for _, item := range reqst.Items {
		if item.Quantity <= 0 {
			http.Error(writer, "Invalid quantity", http.StatusBadRequest)
			return
		}
		catalogItem := handler.itemStore.GetItem(item.ItemID)
		if catalogItem == nil {
			http.Error(writer, "Item not found", http.StatusBadRequest)
			return
		}
		itemTotal := catalogItem.Price * item.Quantity
		total += itemTotal
		lineItem := models.LineItem{
			ItemID:   catalogItem.ID,
			Quantity: item.Quantity,
			Price:    catalogItem.Price,
		}
		lineItems = append(lineItems, lineItem)
	}

	payFunc := handler.PaymentFunc
	if payFunc == nil {
		payFunc = func() error {
			return processPaymentWithRetry(3, 100*time.Millisecond)
		}
	}

	err = payFunc()
	if err != nil {
		http.Error(writer, "Payment failed: "+err.Error(), http.StatusPaymentRequired)
		return
	}

	order := handler.itemStore.CreateOrder(reqst.UserID, lineItems, total, "paid")
	writeJson(writer, http.StatusCreated, order)
}

//! Lecture 2 exercises 
// 1) PATCH /user/cart/items/{id}
func (handler *Handler) UpdateCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPatch {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil || itemID <= 0 {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}

	// Validate catalog existence
	if catalogItem := handler.store.GetItem(itemID); catalogItem == nil {
		http.Error(writer, "Item not found in catalog", http.StatusBadRequest)
		return
	}

	var req struct {
		UserID   int `json:"user_id"`
		Quantity int `json:"quantity"`
	}

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(writer, "Quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	cart := handler.store.UpdateCartItem(req.UserID, itemID, req.Quantity)
	writeJson(writer, http.StatusOK, cart)
}
// DELETE 
func (handler *Handler) DeleteCartItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodDelete {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := strings.TrimPrefix(request.URL.Path, "/user/cart/items/")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(writer, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req struct {
		UserID int `json:"user_id"`
	}

	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(writer, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	found, _ := handler.store.RemoveCartItem(req.UserID, itemID)
	if !found {
		http.Error(writer, "Item not found in cart", http.StatusNotFound)
		return
	}

	writer.WriteHeader(http.StatusNoContent)
}

// 3) POST 
func (handler *Handler) CreateUserOrderFromCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	key := request.Header.Get("Idempotency-Key")
	if key == "" {
		http.Error(writer, "Idempotency-Key header missing", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(request.Body)
	if err != nil {
		http.Error(writer, "Error reading request body", http.StatusBadRequest)
		return
	}
	bodyStr := string(bodyBytes)

	if rec, exists := handler.store.GetIdempotencyRecord(key); exists {
		if rec.RequestBody != bodyStr {
			http.Error(writer, "Idempotency key reused with different body", http.StatusConflict)
			return
		}

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(rec.StatusCode)
		writer.Write(rec.Response)
		return
	}

	var req struct {
		UserID int `json:"user_id"`
	}
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(writer, "Invalid request body", http.StatusBadRequest)
		return
	}

	cart := handler.store.GetCart(req.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(writer, "Cart is empty", http.StatusBadRequest)
		return
	}

	lineItems := []models.LineItem{}
	total := 0

	for _, cItem := range cart.Items {
		item := handler.store.GetItem(cItem.ItemID)
		if item == nil {
			http.Error(writer, "Item not found in catalog", http.StatusBadRequest)
			return
		}
		itemTotal := item.Price * cItem.Quantity
		total += itemTotal
		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: cItem.Quantity,
			Price:    item.Price,
		})
	}

	payFunc := handler.PaymentFunc
	if payFunc == nil {
		payFunc = func() error { return processPaymentWithRetry(3, 100*time.Millisecond) }
	}

	if err := payFunc(); err != nil {
		respBody := []byte(`{"error":"Payment failed"}`)
		handler.store.SaveIdempotencyRecord(key, bodyStr, http.StatusPaymentRequired, respBody)

		writer.Header().Set("Content-Type", "application/json")
		writer.WriteHeader(http.StatusPaymentRequired)
		writer.Write(respBody)
		return
	}

	order := handler.store.CreateOrder(req.UserID, lineItems, total, "paid")
	handler.store.ClearCart(req.UserID)

	respBody, _ := json.Marshal(order)
	handler.store.SaveIdempotencyRecord(key, bodyStr, http.StatusCreated, respBody)

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)
	writer.Write(respBody)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

// for Exercise 1  CreateOrder was added
// for Exercise 2  GetUserOrders was added
// for Exercise 3 mockPayment and processPaymentWithRetry were added
// for Exercise 4 CacheEntry, HandlerWithCache, NewHandlerWithCache, and GetItems (with cache/query params/sorting) were added