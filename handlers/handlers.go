package handlers

import (
	"checkout-api/models"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"path"
	"sort"
	"strconv"
	"sync"
	"time"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems() []*models.Item
	GetItemById(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(id int) []*models.Order
	GetItemsByCategory(category string) []*models.Item
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItemQuantity(userID int, cartID int, quantity int) *models.Cart
	RemoveCartItem(userID int, cartID int) *models.Cart
	DeleteUserCart(userID int)
}

type Handler struct {
	itemStore     ItemStore
	idempotencyMu sync.Mutex
	idempotency   map[string]IdempotencyRecord
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore:   itemStore,
		idempotency: make(map[string]IdempotencyRecord),
	}
}
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	category := query.Get("category")
	sortBy := query.Get("sort")
	var items []*models.Item
	items = handler.itemStore.GetItems()
	if category != "" {
		items = handler.itemStore.GetItemsByCategory(category)
	}
	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price > items[j].Price
		})
	}

	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}
func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	idStr := path.Base(request.URL.Path)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{"error": "invalid ID format, must be an integer"})
		return
	}

	item := handler.itemStore.GetItemById(id)
	if item == nil {
		writeJson(writer, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	writeJson(writer, http.StatusOK, item)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

type OrderItemInput struct {
	ItemId   int `json:"item_id"`
	Quantity int `json:"quantity"`
}

type CreateOrderRequest struct {
	UserId int `json:"user_id"`
}

type IdempotencyRecord struct {
	StatusCode int
	Body       []byte
	BodyHash   string
	ExpiresAt  time.Time
}

func hashBody(body []byte) string {
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:])
}

// helper for saving idempotency response
func (handler *Handler) saveIdempotencyResponse(
	key string,
	statusCode int,
	body []byte,
	bodyHash string,
) {
	handler.idempotencyMu.Lock()
	defer handler.idempotencyMu.Unlock()

	handler.idempotency[key] = IdempotencyRecord{
		StatusCode: statusCode,
		Body:       body,
		BodyHash:   bodyHash,
		ExpiresAt:  time.Now().Add(24 * time.Hour),
	}
}

func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(
			writer,
			http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed,
		)
		return
	}

	//TODO: check userID and add getUserbyId method
	//implementation of idempotency keys
	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": "missing Idempotency-Key header",
		})
		return
	}

	// Read request body
	bodyBytes, err := io.ReadAll(request.Body)
	if err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": "failed to read request body",
		})
		return
	}

	// Create hash of request body
	bodyHash := hashBody(bodyBytes)

	// Check idempotency key
	handler.idempotencyMu.Lock()

	record, exists := handler.idempotency[idempotencyKey]

	if exists {
		if time.Now().Before(record.ExpiresAt) {
			handler.idempotencyMu.Unlock()

			// Same key but different request body
			if record.BodyHash != bodyHash {
				writeJson(writer, http.StatusConflict, map[string]string{
					"error": "idempotency key was already used with a different request body",
				})
				return
			}

			// Same key and same request body
			writer.WriteHeader(record.StatusCode)
			writer.Write(record.Body)
			return
		}

		delete(handler.idempotency, idempotencyKey)
	}

	handler.idempotencyMu.Unlock()

	var req CreateOrderRequest

	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": err.Error(),
		})
		return
	}

	cart := handler.itemStore.GetUserCart(req.UserId)

	if cart == nil {
		writeJson(writer, http.StatusNotFound, map[string]string{
			"error": "cart not found",
		})
		return
	}

	if len(cart.Items) == 0 {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": "no items provided",
		})
		return
	}

	var lineItems []models.LineItem
	var total int

	for _, inputItem := range cart.Items {
		if inputItem.Quantity < 1 {
			writeJson(writer, http.StatusBadRequest, map[string]string{
				"error": "quantity must be at least 1",
			})
			return
		}

		itemRecord := handler.itemStore.GetItemById(inputItem.ItemID)
		if itemRecord == nil {
			writeJson(writer, http.StatusBadRequest, map[string]string{
				"error": "item not found",
			})
			return
		}

		total += itemRecord.Price * inputItem.Quantity

		lineItems = append(lineItems, models.LineItem{
			ItemID:   inputItem.ItemID,
			Quantity: inputItem.Quantity,
			Price:    itemRecord.Price,
		})
	}

	err = ProcessPaymentWithRetry()

	if err != nil {
		body, _ := json.Marshal(map[string]string{
			"error": err.Error(),
		})

		handler.saveIdempotencyResponse(
			idempotencyKey,
			http.StatusPaymentRequired,
			body,
			bodyHash,
		)

		writer.WriteHeader(http.StatusPaymentRequired)
		writer.Write(body)
		return
	}

	status := "paid"

	newOrder := handler.itemStore.CreateOrder(
		req.UserId,
		lineItems,
		total,
		status,
	)

	handler.itemStore.DeleteUserCart(req.UserId)

	body, err := json.Marshal(newOrder)
	if err != nil {
		http.Error(
			writer,
			"failed to encode order",
			http.StatusInternalServerError,
		)
		return
	}

	handler.saveIdempotencyResponse(
		idempotencyKey,
		http.StatusCreated,
		body,
		bodyHash,
	)

	writer.WriteHeader(http.StatusCreated)
	writer.Write(body)
}
func (handler *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {
	idStr := request.PathValue("id")

	id, err := strconv.Atoi(idStr)

	if err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{"error": "invalid ID format, must be an integer"})
		return
	}
	orders := handler.itemStore.GetOrdersByUserId(id)
	if orders == nil {
		writeJson(writer, http.StatusNotFound, map[string]string{"error": "orders not found"})
		return
	}
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	writeJson(writer, http.StatusOK, orders)
}

func ProcessPaymentWithRetry() error {
	delay := time.Millisecond * 100
	var err error
	for i := range 3 {
		if rand.Intn(100) > 50 {
			err = errors.New("payment failed")
		}
		if err == nil {
			return nil
		}
		if i != 2 {
			time.Sleep(delay)
			delay *= 2
		}

	}
	return err
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

func (handler *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}


	if handler.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem := handler.itemStore.GetItemById(item.ItemID)
		if storeItem == nil {
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusBadRequest)
			return
		}
		if item.Quantity <= 0 {
			http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:             fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID:         req.UserID,
		Items:          orderItems,
		LastActivityAt: time.Now(),
	}

	handler.itemStore.CreateUserCart(userCart)
	writeJson(w, http.StatusCreated, userCart)
}

// TODO:Write addItem to the cart logic
func (handler *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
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

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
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

func (handler *Handler) UpdateUserCartItemQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := r.PathValue("id")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	itemExists := false
	for _, item := range cart.Items {
		if item.ItemID == itemID {
			itemExists = true
			break
		}
	}

	if !itemExists {
		http.Error(w, "item not found in cart", http.StatusNotFound)
		return
	}

	updatedCart := handler.itemStore.UpdateCartItemQuantity(
		req.UserID,
		itemID,
		req.Quantity,
	)

	writeJson(w, http.StatusOK, updatedCart)
}

type DeleteCartItemRequest struct {
	UserID int `json:"user_id"`
}

func (handler *Handler) DeleteUserCartItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	itemIDStr := r.PathValue("id")

	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	var req DeleteCartItemRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(req.UserID)
	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}
	itemExists := false

	for _, item := range cart.Items {
		if item.ItemID == itemID {
			itemExists = true
			break
		}
	}

	if !itemExists {
		http.Error(w, "item not found in cart", http.StatusNotFound)
		return
	}

	handler.itemStore.RemoveCartItem(req.UserID, itemID)

	w.WriteHeader(http.StatusNoContent)
}
