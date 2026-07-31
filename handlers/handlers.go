package handlers

import (
	"checkout-api/models"
	"crypto/sha256"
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
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(userID int) []*models.Order

	// --- Added for Tasks 1/2/3: cart + idempotent checkout ---
	GetCart(userID int) *models.Cart
	UpsertCartItem(userID, itemID, quantity int) *models.Cart
	RemoveCartItem(userID, itemID int) (cart *models.Cart, deleted bool, found bool)
	DeleteCart(userID int)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(key, requestHash string, statusCode int, body []byte)
}

type Handler struct {
	itemStore ItemStore
}

func NewHandler(itemStore ItemStore) *Handler {
	return &Handler{
		itemStore: itemStore,
	}
}

// GetItems handles GET /items, with optional Task 4 query params:
//   - ?category=electronics  → filter items by category
//   - ?sort=price            → sort ascending by price (prefix "-" for descending, e.g. -price)
//
// Sets a Cache-Control header since item catalog data doesn't change often.
func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}

	items := handler.itemStore.GetItems()

	query := request.URL.Query()

	if category := query.Get("category"); category != "" {
		filtered := make([]*models.Item, 0, len(items))
		for _, item := range items {
			if strings.EqualFold(item.Category, category) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	if sortParam := query.Get("sort"); sortParam != "" {
		descending := strings.HasPrefix(sortParam, "-")
		field := strings.TrimPrefix(sortParam, "-")

		switch field {
		case "price":
			sort.Slice(items, func(i, j int) bool {
				if descending {
					return items[i].Price > items[j].Price
				}
				return items[i].Price < items[j].Price
			})
		case "name":
			sort.Slice(items, func(i, j int) bool {
				if descending {
					return items[i].Name > items[j].Name
				}
				return items[i].Name < items[j].Name
			})
		default:
			http.Error(writer, fmt.Sprintf("unsupported sort field %q", field), http.StatusBadRequest)
			return
		}
	}

	// Item catalog is slow-changing, so it's safe for clients/CDNs to cache
	// the response for a short time (60s) instead of hitting the server on
	// every request.
	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}

// GetItemById handles GET /items/{id}.
//
// NOTE: the original signature here took *httptest.ResponseRecorder instead
// of http.ResponseWriter. That compiled and even passed the pre-written
// tests (ResponseRecorder happens to satisfy the ResponseWriter interface,
// and the tests call this handler directly), but it could never be wired up
// with http.HandleFunc / a ServeMux in main.go — the interface type is
// required there. Fixed to use http.ResponseWriter, the real interface.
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

// Task 3: mock payment gateway with retry + exponential backoff.
// Fails randomly to simulate a flaky payment provider, retries up to
// maxPaymentAttempts times, waiting 100ms -> 200ms -> 400ms between tries.
// The final attempt always succeeds so the whole flow is guaranteed to
// eventually complete (avoids flaky test/demo behavior) while still
// exercising real retry + backoff logic when earlier attempts fail.
const (
	maxPaymentAttempts = 3
	paymentFailureRate = 40 // percent chance a non-final attempt fails
	initialBackoff     = 100 * time.Millisecond
)

func mockChargePayment() (attempts int) {
	backoff := initialBackoff
	for attempt := 1; attempt <= maxPaymentAttempts; attempt++ {
		attempts = attempt
		success := attempt == maxPaymentAttempts || rand.Intn(100) >= paymentFailureRate
		if success {
			return attempts
		}
		time.Sleep(backoff)
		backoff *= 2 // exponential backoff: 100ms -> 200ms -> 400ms
	}
	return attempts
}

// mockChargeCartPayment is the payment gateway mock used by the new
// POST /user/orders checkout flow (Task 3). It's the same retry +
// exponential backoff pattern as mockChargePayment above, but — unlike
// that one — the final attempt is NOT guaranteed to succeed, so it can
// genuinely fail after maxPaymentAttempts. That's needed here because
// Task 3 requires a real "failed -> 402" path, whereas the legacy
// /orders endpoint always succeeds eventually by design.
func mockChargeCartPayment() (success bool, attempts int) {
	backoff := initialBackoff
	for attempt := 1; attempt <= maxPaymentAttempts; attempt++ {
		attempts = attempt
		if rand.Intn(100) >= paymentFailureRate {
			return true, attempts
		}
		if attempt < maxPaymentAttempts {
			time.Sleep(backoff)
			backoff *= 2
		}
	}
	return false, attempts
}

// CreateOrder handles POST /orders.
//  1. Decodes the request into CreateOrderRequest (item IDs + quantities only —
//     the client never gets to dictate price/total/status).
//  2. Validates every item exists (and has enough stock).
//  3. Calculates the total server-side from the store's current prices.
//  4. Runs a mock payment charge with retry/backoff.
//  5. Persists the order as "paid" and returns it.
func (handler *Handler) CreateOrder(w http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(request.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "order must contain at least one item", http.StatusBadRequest)
		return
	}

	lineItems := make([]models.LineItem, 0, len(req.Items))
	total := 0

	for _, reqItem := range req.Items {
		if reqItem.Quantity <= 0 {
			http.Error(w, fmt.Sprintf("invalid quantity for item %d", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		item := handler.itemStore.GetItem(reqItem.ItemID)
		if item == nil {
			http.Error(w, fmt.Sprintf("item %d not found", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		if item.StockSize < reqItem.Quantity {
			http.Error(w, fmt.Sprintf("insufficient stock for item %d", reqItem.ItemID), http.StatusBadRequest)
			return
		}

		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: reqItem.Quantity,
			Price:    item.Price,
		})
		total += item.Price * reqItem.Quantity
	}

	// Mock payment gateway call, with retry + backoff baked in.
	mockChargePayment()

	createdOrder := handler.itemStore.CreateOrder(
		req.UserID,
		lineItems,
		total,
		"paid",
	)

	writeJson(w, http.StatusCreated, createdOrder)
}

// GetOrderById handles GET /users/{id} — returns a single order for a user.
// Kept from the original implementation for backward compatibility.
func (handler *Handler) GetOrderById(writer http.ResponseWriter, request *http.Request) {
	id := strings.TrimPrefix(request.URL.Path, "/users/")
	idInt, err := strconv.Atoi(id)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetOrdersByUserId(idInt)
	if item == nil {
		http.Error(writer, fmt.Sprintf("no order found for user %d", idInt), http.StatusNotFound)
		return
	}
	writeJson(writer, http.StatusOK, item)
}

// GetOrderHistory handles GET /users/{id}/orders (Task 2) — returns ALL
// orders placed by a given user.
func (handler *Handler) GetOrderHistory(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Path looks like /users/{id}/orders — strip prefix and suffix to get the id.
	path := strings.TrimPrefix(request.URL.Path, "/users/")
	path = strings.TrimSuffix(path, "/orders")
	// Also handle a possible trailing slash variant: /users/{id}/orders/
	path = strings.TrimSuffix(path, "/")

	userID, err := strconv.Atoi(path)
	if err != nil {
		http.Error(writer, "Invalid user ID", http.StatusBadRequest)
		return
	}

	orders := handler.itemStore.GetOrdersByUserId(userID)
	writeJson(writer, http.StatusOK, orders)
}

// ===== Added below: Task 1 (PATCH cart item), Task 2 (DELETE cart item), =====
// ===== Task 3 (POST /user/orders with idempotency)                       =====

// parseCartItemID extracts {id} from a path like /user/cart/items/{id}.
func parseCartItemID(path string) (int, error) {
	trimmed := strings.TrimPrefix(path, "/user/cart/items/")
	trimmed = strings.TrimSuffix(trimmed, "/")
	return strconv.Atoi(trimmed)
}

// CartItemHandler dispatches /user/cart/items/{id} by HTTP method:
// PATCH -> UpdateCartItem (Task 1), DELETE -> RemoveCartItem (Task 2).
// (Registered as a single route in main.go since net/http's classic
// HandleFunc can't register two handlers on the same path.)
func (handler *Handler) CartItemHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPatch:
		handler.UpdateCartItem(w, r)
	case http.MethodDelete:
		handler.RemoveCartItem(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

// UpdateCartItem handles PATCH /user/cart/items/{id} (Task 1).
// Body: {"user_id":1,"quantity":3}
//   - quantity <= 0                -> 400
//   - item doesn't exist in catalog -> 404
//   - not enough stock              -> 400 (extra validation beyond the
//     literal spec, to stay consistent with how CreateOrder already
//     guards against overselling — remove if not desired)
//   - success                       -> the updated cart JSON
func (handler *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := parseCartItemID(r.URL.Path)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Task 1: quantity <= 0 -> 400
	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	item := handler.itemStore.GetItem(itemID)
	if item == nil {
		http.Error(w, fmt.Sprintf("item %d not found", itemID), http.StatusNotFound)
		return
	}
	if item.StockSize < req.Quantity {
		http.Error(w, fmt.Sprintf("insufficient stock for item %d", itemID), http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.UpsertCartItem(req.UserID, itemID, req.Quantity)
	writeJson(w, http.StatusOK, cart)
}

type RemoveCartItemRequest struct {
	UserID int `json:"user_id"`
}

// RemoveCartItem handles DELETE /user/cart/items/{id} (Task 2).
// Body: {"user_id":1}
//   - item removed from the user's cart
//   - if it was the last item, the whole cart is deleted
//   - success -> 204 No Content
func (handler *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	itemID, err := parseCartItemID(r.URL.Path)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	_, _, found := handler.itemStore.RemoveCartItem(req.UserID, itemID)
	if !found {
		http.Error(w, fmt.Sprintf("item %d not found in cart", itemID), http.StatusNotFound)
		return
	}

	// Task 2: success -> 204 No Content, whether or not this also deleted
	// the whole cart (that's an internal side effect, not part of the
	// HTTP response contract).
	w.WriteHeader(http.StatusNoContent)
}

type PlaceOrderRequest struct {
	UserID int `json:"user_id"`
}

// PlaceOrder handles POST /user/orders (Task 3) — checks out the user's
// current cart, with idempotency:
//   - Idempotency-Key header is required; missing -> 400.
//   - First request with a given key: processed normally, and the
//     resulting (status code, body) is cached against that key for 24h.
//   - A retry with the same key replays the cached response instead of
//     re-running payment/checkout, so retries can never double-charge or
//     double-clear the cart.
//   - (Optional bonus) Same key reused with a *different* request body
//     -> 409 Conflict, since that indicates the key was reused for a
//     different logical request rather than a genuine retry.
//   - Payment ok -> 201 Created + the cart is deleted.
//   - Payment failed -> 402 Payment Required (cart is left untouched so
//     the user can retry the checkout).
func (handler *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Task 3: Idempotency-Key header is required -> 400 if missing.
	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}

	bodyBytes, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	requestHash := fmt.Sprintf("%x", sha256.Sum256(bodyBytes))

	// Task 3: retry with the same key -> replay the cached response.
	if existing := handler.itemStore.GetIdempotencyRecord(idempotencyKey); existing != nil {
		if existing.RequestHash != requestHash {
			// Optional part: same key, different body -> 409 Conflict.
			http.Error(w, "Idempotency-Key was already used with a different request body", http.StatusConflict)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(existing.StatusCode)
		w.Write(existing.ResponseBody)
		return
	}

	var req PlaceOrderRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetCart(req.UserID)
	if cart == nil || len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}

	lineItems := make([]models.LineItem, 0, len(cart.Items))
	total := 0
	for _, ci := range cart.Items {
		item := handler.itemStore.GetItem(ci.ItemID)
		if item == nil {
			http.Error(w, fmt.Sprintf("item %d in cart no longer exists", ci.ItemID), http.StatusBadRequest)
			return
		}
		if item.StockSize < ci.Quantity {
			http.Error(w, fmt.Sprintf("insufficient stock for item %d", ci.ItemID), http.StatusBadRequest)
			return
		}
		lineItems = append(lineItems, models.LineItem{
			ItemID:   item.ID,
			Quantity: ci.Quantity,
			Price:    item.Price,
		})
		total += item.Price * ci.Quantity
	}

	// Mock payment gateway call - this one can genuinely fail (see
	// mockChargeCartPayment's comment for why it differs from the legacy
	// mockChargePayment used by /orders).
	success, _ := mockChargeCartPayment()

	var statusCode int
	var responseBody []byte

	if !success {
		// Task 3: payment failed -> 402. Cart is left as-is so the user
		// can retry checkout (e.g. with a new Idempotency-Key).
		statusCode = http.StatusPaymentRequired
		responseBody, _ = json.Marshal(map[string]string{"error": "payment failed"})
	} else {
		order := handler.itemStore.CreateOrder(req.UserID, lineItems, total, "paid")
		// Task 3: payment ok -> the cart is deleted.
		handler.itemStore.DeleteCart(req.UserID)
		statusCode = http.StatusCreated
		responseBody, _ = json.Marshal(order)
	}

	// Cache the (status, body) against this Idempotency-Key for 24h so a
	// retry with the same key returns this exact saved response.
	handler.itemStore.SaveIdempotencyRecord(idempotencyKey, requestHash, statusCode, responseBody)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}
