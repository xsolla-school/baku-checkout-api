package handlers

import (
	"checkout-api/auth"
	"checkout-api/models"
	"checkout-api/store"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	UserOrderHistory(ctx context.Context, id int) ([]*models.Order, error)
	CreateUserCart(ctx context.Context, userID int, cart *models.CreateCartRequest) (*models.Cart, error)
	GetUserCart(ctx context.Context, userId int) (*models.Cart, error)
	UpdateItemQuantity(ctx context.Context, userID int, itemID int, quantity int) (*models.Cart, bool, error)
	DeleteItemFromCart(ctx context.Context, userID int, itemID int) (*models.Cart, bool, error)
	IKeyExists(ctx context.Context, key string, requestHas string, paymentRequest *models.PaymentRequest) (*models.PaymentResponse, bool, bool, error)
	CompleteIdempotencyKey(ctx context.Context, key string) (*models.PaymentResponse, error)
	DeleteKey(ctx context.Context, idempotentKey string) error
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{itemStore: itemStore}
}

func (handler *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	items, err := handler.itemStore.GetItems(r.Context())
	if err != nil {
		http.Error(w, "unable to retrieve items", http.StatusInternalServerError)
		return
	}
	writeJson(w, http.StatusOK, items)
}

func (handler *Handler) GetItem(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	id, err := strconv.Atoi(strings.TrimPrefix(r.URL.Path, "/items/"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	item, err := handler.itemStore.GetItem(r.Context(), id)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if item == nil {
		http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
		return
	}
	writeJson(w, http.StatusOK, item)
}

func (handler *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}
	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	var orderRequest models.CreateOrderRequest

	if err := json.NewDecoder(r.Body).Decode(&orderRequest); err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	if len(orderRequest.LineItems) == 0 {
		http.Error(w, "order must contain at least one item", http.StatusBadRequest)
		return
	}

	totalPrice := 0

	for i, lineItem := range orderRequest.LineItems {
		if lineItem.ItemID <= 0 {
			http.Error(w, "invalid item ID", http.StatusBadRequest)
			return
		}

		if lineItem.Quantity <= 0 || lineItem.Quantity > 400 {
			http.Error(w, "invalid item quantity", http.StatusBadRequest)
			return
		}

		item, err := handler.itemStore.GetItem(r.Context(), lineItem.ItemID)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		if item == nil {
			http.Error(w, "item not found", http.StatusBadRequest)
			return
		}

		orderRequest.LineItems[i].Price = item.Price
		totalPrice += item.Price * lineItem.Quantity
	}

	if err := processPaymentWithRetry(); err != nil {
		http.Error(w, "payment failed", http.StatusPaymentRequired)
		return
	}

	order, err := handler.itemStore.CreateOrder(r.Context(), userID, orderRequest.LineItems, totalPrice, "paid")
	if errors.Is(err, store.ErrOutOfStock) {
		http.Error(w, "item is out of stock", http.StatusConflict)
		return
	}

	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, order)
}
func (handler *Handler) UserOrderHistory(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	order, err := handler.itemStore.UserOrderHistory(r.Context(), id)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if len(order) == 0 {
		http.Error(w, "no orders", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, order)
}

// HOMEWORK 2

func (handler *Handler) CreateUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	var req models.CreateCartRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	if userID <= 0 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	existingCart, err := handler.itemStore.GetUserCart(r.Context(), userID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if existingCart != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	for i, lineItem := range req.Items {
		if lineItem.Quantity <= 0 {
			http.Error(w, "quantity must be greater than zero", http.StatusBadRequest)
			return
		}

		item, err := handler.itemStore.GetItem(r.Context(), lineItem.ItemID)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}
		if item == nil {
			http.Error(w, "not found", http.StatusBadRequest)
			return
		}
		req.Items[i].Price = item.Price
	}

	cart, err := handler.itemStore.CreateUserCart(r.Context(), userID, &req)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	writeJson(w, http.StatusCreated, cart)

}

func (handler *Handler) UpdateItemQuantity(
	w http.ResponseWriter,
	r *http.Request,
) {
	if r.Method != http.MethodPatch {
		http.Error(
			w,
			http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed,
		)
		return
	}

	var req models.UpdateItemQuantity

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	if req.Quantity <= 0 || req.Quantity > 400 {
		http.Error(w, "wrong item quantity", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(
			w,
			http.StatusText(http.StatusBadRequest),
			http.StatusBadRequest,
		)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	cart, updated, err := handler.itemStore.UpdateItemQuantity(r.Context(), userID, itemID, req.Quantity)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	if !updated {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	writeJson(w, http.StatusOK, cart)
}

func (handler *Handler) DeleteItemFromCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "DELETE" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	itemID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	cart, deleted, err := handler.itemStore.DeleteItemFromCart(r.Context(), userID, itemID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if cart == nil {
		http.Error(w, "cart not found", http.StatusNotFound)
		return
	}

	if !deleted {
		http.Error(w, "item not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (handler *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userID, ok := auth.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, http.StatusText(http.StatusUnauthorized), http.StatusUnauthorized)
		return
	}

	cart, err := handler.itemStore.GetUserCart(r.Context(), userID)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if cart == nil {
		writeJson(w, http.StatusOK, map[string]string{
			"id": "",
		})
		return
	}

	writeJson(w, http.StatusOK, cart)
}

func (handler *Handler) SubmitOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	iKey := r.Header.Get("Idempotency-Key")
	if iKey == "" {
		http.Error(w, "missing Idempotency-Key", http.StatusBadRequest)
		return
	}

	var paymentRequest models.PaymentRequest
	err := json.NewDecoder(r.Body).Decode(&paymentRequest)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusBadRequest), http.StatusBadRequest)
		return
	}
	if paymentRequest.UserId <= 0 {
		http.Error(w, "invalid user ID", http.StatusBadRequest)
		return
	}

	if len(paymentRequest.Items) == 0 {
		http.Error(w, "payment must contain items", http.StatusBadRequest)
		return
	}

	for _, item := range paymentRequest.Items {
		if item.ItemID <= 0 || item.Quantity <= 0 {
			http.Error(w, "invalid payment item", http.StatusBadRequest)
			return
		}
	}

	canonicalBody, err := json.Marshal(paymentRequest)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	hash := sha256.Sum256(canonicalBody)
	requestHash := hex.EncodeToString(hash[:])

	response, exists, conflict, err := handler.itemStore.IKeyExists(r.Context(), iKey, requestHash, &paymentRequest)
	if err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	if conflict {
		http.Error(w, "Idempotency-Key was already used with diff body", http.StatusConflict)
		return
	}

	if exists {
		if response.Status == "PENDING" {
			writeJson(w, http.StatusAccepted, response)
			return
		}
		writeJson(w, http.StatusOK, response)
		return

	} else {

		if err := processPaymentWithRetry(); err != nil {
			err = handler.itemStore.DeleteKey(r.Context(), iKey)
			if err != nil {
				http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
				return
			}
			http.Error(w, "payment failed", http.StatusPaymentRequired)
			return
		}

		response, err = handler.itemStore.CompleteIdempotencyKey(r.Context(), iKey)
		if err != nil {
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
			return
		}

		writeJson(w, http.StatusOK, response)
	}
}

func writeJson(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
