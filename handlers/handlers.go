package handlers

import (
	"checkout-api/models"
	"context"
	crand "crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// Implement HTTP handlers:
// - NewHandler(s *store.Store) — constructor
// - GetItems: GET /items → return all items as JSON
// - CreateOrder: POST /orders → decode request, validate items, calculate total, mock payment, create order

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(id int) *models.Item
	CreateItem(item *models.Item)
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserID(userID int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItemQuantity(userID int, itemID int, quantity int) (*models.Cart, error)
	DeleteCartItem(userID int, itemID int) (*models.Cart, bool, error)
	DeleteUserCart(userID int)
	ReserveIdempotencyRecord(key string, requestBody []byte, idempotencyCacheDuration time.Duration) (*models.IdempotencyRecord, string)
	CompleteIdempotencyRecord(record *models.IdempotencyRecord, statusCode int, contentType string, responseBody []byte)
	CreateUser(ctx context.Context, username string, passwordHash string) (*models.User, error)
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	CreateRefreshToken(ctx context.Context, token *models.RefreshToken) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	RevokeRefreshToken(ctx context.Context, token string) error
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

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(writer, "unauthorized, who even are you?", http.StatusUnauthorized)
		return
	}
	req.UserID = userID // override with token's user id, no spoofing allowed!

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

	paymentResult, err := processMockPaymentFn()
	if err != nil {
		writeJson(writer, http.StatusPaymentRequired, map[string]any{
			"error":   paymentResult.Error,
			"payment": paymentResult,
		})
		return
	}

	status := "pending"
	if paymentResult.Success {
		status = "paid"
	}

	order := handler.itemStore.CreateOrder(req.UserID, lineItems, total, status)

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
	items, err := handler.itemStore.GetItems(request.Context())
	if err != nil {
		writeJson(writer, http.StatusInternalServerError, map[string]string{"error": "failed to fetch items"})
		return
	}

	items = filterItemsByCategory(items, category)

	normalizedSortParam := strings.ToLower(sortParam)

	switch normalizedSortParam {
	case "price", "price_ascending":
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

	normalizedCategory := strings.ToLower(category)
	filteredItems := make([]*models.Item, 0, len(items))
	for _, item := range items {
		if strings.ToLower(item.Category) == normalizedCategory {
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

var processMockPaymentFn = processMockPayment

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

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(writer, "unauthorized, nope", http.StatusUnauthorized)
		return
	}
	req.UserID = userID // force token's user id

	if len(req.ItemIDs) == 0 {
		http.Error(writer, "empty cart cannot be created", http.StatusBadRequest)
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
	finalCart := handler.itemStore.GetUserCart(req.UserID)
	if finalCart == nil {
		finalCart = userCart
	}
	writeJson(writer, http.StatusCreated, finalCart)
}

//  handler for getting  cart by user id, for GET /cart?user_id={user_id}

func (handler *Handler) GetUserCart(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodGet {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(writer, "unauthorized, who are u", http.StatusUnauthorized)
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
	if conversionError != nil || itemID <= 0 {
		http.Error(responseWriter, "invalid item id", http.StatusBadRequest)
		return
	}

	var requestBody UpdateCartItemQuantityRequest
	decodeError := json.NewDecoder(request.Body).Decode(&requestBody)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(responseWriter, "unauthorized, nope", http.StatusUnauthorized)
		return
	}
	requestBody.UserID = userID // force token's user id

	// quantity < 0 is invalid
	if requestBody.Quantity < 0 {
		http.Error(responseWriter, "invalid quantity", http.StatusBadRequest)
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
	if conversionError != nil || itemID <= 0 {
		http.Error(responseWriter, "invalid item id", http.StatusBadRequest)
		return
	}

	var requestBody DeleteCartItemRequest
	decodeError := json.NewDecoder(request.Body).Decode(&requestBody)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(responseWriter, "unauthorized, bye", http.StatusUnauthorized)
		return
	}
	requestBody.UserID = userID // force token's user id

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

	// decode
	var requestPayload CreateOrderFromUserCartRequest
	decodeError := json.Unmarshal(requestBodyBytes, &requestPayload)
	if decodeError != nil {
		http.Error(responseWriter, "Invalid JSON request body", http.StatusBadRequest)
		return
	}

	userID, ok := request.Context().Value("user_id").(int)
	if !ok || userID <= 0 {
		http.Error(responseWriter, "unauthorized", http.StatusUnauthorized)
		return
	}
	requestPayload.UserID = userID // lock it down

	// reserve our spot before payment starts, so the same key cannot make two orders
	idempotencyRecord, idempotencyState := handler.itemStore.ReserveIdempotencyRecord(idempotencyHeaderValue, requestBodyBytes, 24*time.Hour)
	switch idempotencyState {
	case models.IdempotencyConflict:
		http.Error(responseWriter, "Idempotency-Key reused with a different request body", http.StatusConflict)
		return
	case models.IdempotencyCached:
		writeIdempotencyRecord(responseWriter, idempotencyRecord)
		return
	case models.IdempotencyProcessing:
		// another matching request is still running, wait and replay its result
		<-idempotencyRecord.Finished
		writeIdempotencyRecord(responseWriter, idempotencyRecord)
		return
	}

	userCart := handler.itemStore.GetUserCart(requestPayload.UserID)
	if userCart == nil || len(userCart.Items) == 0 {
		writeIdempotentError(responseWriter, handler, idempotencyRecord, http.StatusBadRequest, "Cart is empty or does not exist")
		return
	}

	totalAmountInCents := 0
	for index := 0; index < len(userCart.Items); index++ {
		// cart item price is already quantity * item price, former approach caused double counting and overcharging on multiple quantity items
		totalAmountInCents += userCart.Items[index].Price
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

	// saving the finished response into idempotency cache (24h)
	handler.itemStore.CompleteIdempotencyRecord(idempotencyRecord, statusCode, "application/json", responseBytes)

	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(statusCode)
	responseWriter.Write(responseBytes)
}

func writeIdempotencyRecord(responseWriter http.ResponseWriter, record *models.IdempotencyRecord) {
	if record.ContentType != "" {
		responseWriter.Header().Set("Content-Type", record.ContentType)
	}
	responseWriter.WriteHeader(record.StatusCode)
	responseWriter.Write(record.ResponseBody)
}

func writeIdempotentError(responseWriter http.ResponseWriter, handler *Handler, record *models.IdempotencyRecord, statusCode int, message string) {
	responseBody := []byte(message + "\n")
	handler.itemStore.CompleteIdempotencyRecord(record, statusCode, "text/plain; charset=utf-8", responseBody)
	http.Error(responseWriter, message, statusCode)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (handler *Handler) SignUpUser(responseWriter http.ResponseWriter, httpRequest *http.Request) {
	if httpRequest.Method != http.MethodPost {
		http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var signUpRequest models.SignUpRequest
	err := json.NewDecoder(httpRequest.Body).Decode(&signUpRequest)
	if err != nil || signUpRequest.Username == "" || signUpRequest.Password == "" {
		http.Error(responseWriter, "Invalid request payload", http.StatusBadRequest)
		return
	}

	// we use bcrypt now cuz we secure
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(signUpRequest.Password), bcrypt.DefaultCost)
	if err != nil {
		http.Error(responseWriter, "failed to hash password, whatever", http.StatusInternalServerError)
		return
	}
	passwordHash := string(hashedPassword)

	user, err := handler.itemStore.CreateUser(httpRequest.Context(), signUpRequest.Username, passwordHash)
	if err != nil {
		http.Error(responseWriter, "Could not create user", http.StatusInternalServerError)
		return
	}

	responseWriter.Header().Set("Content-Type", "application/json")
	responseWriter.WriteHeader(http.StatusCreated)
	json.NewEncoder(responseWriter).Encode(user)
}

// helper to make some random bytes
func generateRandomToken() string {
	b := make([]byte, 32)
	crand.Read(b)
	return base64.URLEncoding.EncodeToString(b)
}

// login user and give them some tokens
func (handler *Handler) LoginUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req models.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request body", http.StatusBadRequest)
		return
	}

	user, err := handler.itemStore.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		http.Error(w, "invalid credentials", http.StatusUnauthorized)
		return
	}

	// make jwt
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "supersecretjwtkeythatshouldbechangedinprod" // fallback
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		http.Error(w, "failed to create token", http.StatusInternalServerError)
		return
	}

	// make refresh token
	refreshToken := generateRandomToken()
	rtModel := &models.RefreshToken{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}

	if err := handler.itemStore.CreateRefreshToken(r.Context(), rtModel); err != nil {
		http.Error(w, "failed to save refresh token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]string{
		"access_token":  tokenString,
		"refresh_token": refreshToken,
	})
}

// get new token using refresh token via header (required!)
func (handler *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	authHeader := r.Header.Get("Authorization")
	if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
		http.Error(w, "missing or invalid auth header", http.StatusUnauthorized)
		return
	}
	oldToken := strings.TrimPrefix(authHeader, "Bearer ")

	rt, err := handler.itemStore.GetRefreshToken(r.Context(), oldToken)
	if err != nil || rt.Revoked || time.Now().After(rt.ExpiresAt) {
		http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
		return
	}

	// revoke old
	handler.itemStore.RevokeRefreshToken(r.Context(), oldToken)

	// make new access token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": rt.UserID,
		"exp":     time.Now().Add(15 * time.Minute).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "supersecretjwtkeythatshouldbechangedinprod"
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		http.Error(w, "failed to create token", http.StatusInternalServerError)
		return
	}

	// make new refresh token
	newRefreshToken := generateRandomToken()
	newRtModel := &models.RefreshToken{
		Token:     newRefreshToken,
		UserID:    rt.UserID,
		ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
		Revoked:   false,
	}

	if err := handler.itemStore.CreateRefreshToken(r.Context(), newRtModel); err != nil {
		http.Error(w, "failed to save new refresh token", http.StatusInternalServerError)
		return
	}

	writeJson(w, http.StatusOK, map[string]string{
		"access_token":  tokenString,
		"refresh_token": newRefreshToken,
	})
}
