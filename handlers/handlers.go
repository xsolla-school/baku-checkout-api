package handlers

import (
	"checkout-api/dto"
	"checkout-api/models"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"math/rand"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"
)

type ItemStore interface {
	GetItems() []*models.Item
	GetItem(id int) *models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(userId int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	DeleteUserCart(userID int)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	CreateIdempotencyRecord(key string, record *models.IdempotencyRecord)
	DeleteIdempotencyRecord(key string)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}
func (h *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	category := request.URL.Query().Get("category")
	sortByPrice := request.URL.Query().Get("sort")
	items := h.itemStore.GetItems()

	if sortByPrice == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price < items[j].Price
		})
	}

	if category != "" {
		itemByCategory := make([]*models.Item, 0, len(items))
		for _, item := range items {
			if strings.EqualFold(item.Category, category) {
				itemByCategory = append(itemByCategory, item)
			}
		}
		writeJson(writer, http.StatusOK, itemByCategory)
		return
	}

	writeJson(writer, http.StatusOK, items)
}

func (h *Handler) GetItem(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	id := chi.URLParam(request, "id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(writer, "ID is not a number", http.StatusBadRequest)
	}
	item := h.itemStore.GetItem(idInt)
	if item == nil {
		http.Error(writer, fmt.Sprintf("item with id %d not found", idInt), http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

func (h *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, "This method is not allowed",
			http.StatusMethodNotAllowed)
		return
	}
	var req dto.CreateOrderRequest

	err := json.NewDecoder(request.Body).Decode(&req)
	if err != nil {
		http.Error(writer, "Invalid JSON", http.StatusBadRequest)
		return
	}
	price := 0

	lineItems := []models.LineItem{}

	for _, lineItem := range req.Items {
		item := h.itemStore.GetItem(lineItem.ItemId)
		if item == nil {
			http.Error(writer, "Item not found", http.StatusBadRequest)
			return
		}
		if lineItem.Quantity <= 0 {
			http.Error(writer, "Quantity must be greater than 0 and different than 0", http.StatusBadRequest)
			return
		}
		price += item.Price * lineItem.Quantity

		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: lineItem.Quantity,
			Price:    item.Price,
		})

	}

	createdOrder := h.itemStore.CreateOrder(
		req.UserID,
		lineItems,
		price,
		"paid",
	)

	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(http.StatusCreated)

	err = json.NewEncoder(writer).Encode(createdOrder)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}

}

func (h *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	id := chi.URLParam(request, "id")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(writer, "ID is not a number", http.StatusBadRequest)
		return
	}

	order := h.itemStore.GetOrdersByUserId(idInt)
	if order == nil {
		http.Error(writer, fmt.Sprintf("order with id %d not found", idInt), http.StatusNotFound)
	}
	writeJson(writer, http.StatusOK, order)

}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dto.CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if h.itemStore.GetUserCart(req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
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
			http.Error(w, fmt.Sprintf("Item %d not found", item.ItemID), http.StatusNotFound)
			return
		}
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}

	userCart := &models.Cart{
		ID:       fmt.Sprintf("cart_%d", time.Now().UnixNano()),
		UserID:   req.UserID,
		Items:    orderItems,
		Activity: time.Now(),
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

	cart := h.itemStore.GetUserCart(userID)
	if time.Since(cart.Activity) > 30*time.Minute {
		h.itemStore.DeleteUserCart(userID)
		return
	}
	cart.Activity = time.Now()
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

func (h *Handler) UpdateQuantityOfItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.UpdateQuantityRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than or equal to 0", http.StatusBadRequest)
		return
	}

	itemId := chi.URLParam(r, "id")
	idInt, _ := strconv.Atoi(itemId)
	userCart := h.itemStore.GetUserCart(req.UserID)
	if userCart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	for i, _ := range userCart.Items {
		if userCart.Items[i].ItemID != idInt {
			continue
		}
		userCart.Items[i].Quantity = req.Quantity
		itemPrice := h.itemStore.GetItem(userCart.Items[i].ItemID)
		userCart.Items[i].Price = itemPrice.Price * userCart.Items[i].Quantity
		break
	}

	userCart = &models.Cart{
		ID:     userCart.ID,
		UserID: userCart.UserID,
		Items:  userCart.Items,
	}
	writeJson(w, http.StatusOK, userCart)
}

func (h *Handler) RemoveItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.DeleteCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	itemId := chi.URLParam(r, "id")
	itemInt, err := strconv.Atoi(itemId)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}
	userCart := h.itemStore.GetUserCart(req.UserID)
	if userCart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}
	for i, _ := range userCart.Items {
		if userCart.Items[i].ItemID != itemInt {
			continue
		}
		userCart.Items = append(userCart.Items[:i], userCart.Items[i+1:]...)
		if len(userCart.Items) == 0 {
			h.itemStore.DeleteUserCart(userCart.UserID)
		}
	}
	userCart.Activity = time.Now()
	w.WriteHeader(204)
	return

}

func mockProcessPayment(amount int) dto.PaymentResult {
	backoff := 100 * time.Millisecond
	for attempt := 1; attempt <= 4; attempt++ {
		if amount <= 0 || amount >= 1000000 {
			return dto.PaymentResult{
				Success: false,
				Error:   "Invalid amount",
			}
		}
		if rand.Intn(2) == 1 {
			return dto.PaymentResult{
				Success:       true,
				TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
			}
		}
		fmt.Printf("Attempt %d failed\n", attempt)
		if attempt == 4 {
			break
		}
		time.Sleep(backoff)
		backoff *= 2
	}

	return dto.PaymentResult{
		Success: false,
		Error:   "Payment failed after retries",
	}
}

func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.CreatePlaceHolderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	userID := req.UserID

	if userID == 0 || userID < 0 {
		http.Error(w, "invalid user id", http.StatusBadRequest)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "missing idempotency key", http.StatusBadRequest)
		return
	}

	record := h.itemStore.GetIdempotencyRecord(idempotencyKey)

	if record != nil {
		if req.UserID != record.Response.UserID {
			http.Error(w, "idempotency key is same with different request bodies", http.StatusConflict)
			return
		}
		if time.Since(record.CreatedAt) < 24*time.Hour {
			writeJson(w, http.StatusCreated, record.Response)
			return
		} else {
			h.itemStore.DeleteIdempotencyRecord(idempotencyKey)
		}
	}

	cart := h.itemStore.GetUserCart(userID)
	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	order := &models.Order{
		UserID:     userID,
		Items:      cart.Items,
		TotalPrice: 0,
		Status:     "paid",
	}

	for _, item := range cart.Items {
		order.TotalPrice += item.Price
	}
	payment := mockProcessPayment(order.TotalPrice)
	if payment.Success != true {
		http.Error(w, "payment failed", http.StatusInternalServerError)
	}
	order = h.itemStore.CreateOrder(
		order.UserID,
		order.Items,
		order.TotalPrice,
		order.Status,
	)

	h.itemStore.CreateIdempotencyRecord(
		idempotencyKey,
		&models.IdempotencyRecord{
			Response:  order,
			CreatedAt: time.Now(),
		},
	)

	h.itemStore.DeleteUserCart(userID)
	writeJson(w, http.StatusCreated, order)
}
