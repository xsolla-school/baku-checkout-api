package handlers

import (
	"checkout-api/auth"
	"checkout-api/dtos"
	"checkout-api/middleware"
	"checkout-api/models"
	"checkout-api/store"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"path"
	"sort"
	"strconv"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// ItemStore is everything a Handler needs from persistence. PostgresStore
// implements this once all the TODOs are filled in (homework #1).
type ItemStore interface {
	GetItems() []*models.Item
	GetItemById(id int) *models.Item
	GetItemsByCategory(category string) []*models.Item
	CreateOrder(userID int, items []models.LineItem, total int, status string) *models.Order
	GetOrdersByUserId(id int) []*models.Order
	CreateUserCart(cart *models.Cart)
	GetUserCart(userID int) *models.Cart
	UpdateCartItemQuantity(userID int, itemID int, quantity int) *models.Cart
	RemoveCartItem(userID int, itemID int) *models.Cart
	DeleteUserCart(userID int)
	GetIdempotencyRecord(key string) *models.IdempotencyRecord
	SaveIdempotencyRecord(rec *models.IdempotencyRecord)
	GetUserByUsername(username string) *models.User
	CreateUser(username, hashedPassword, firstName, lastName string) *models.User
	SaveRefreshToken(refreshToken *models.RefreshToken) error
	GetRefreshToken(token string) *models.RefreshToken
	DeactivateRefreshToken(token string) error
}

type Handler struct {
	itemStore ItemStore
	auth      *auth.Manager
	cache     *store.RedisCache
}

func NewHandler(itemStore ItemStore, authManager *auth.Manager, cache *store.RedisCache) *Handler {
	return &Handler{itemStore: itemStore, auth: authManager, cache: cache}
}

func (handler *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	query := request.URL.Query()
	category := query.Get("category")
	sortBy := query.Get("sort")

	var items []*models.Item
	if category != "" {
		items = handler.itemStore.GetItemsByCategory(category)
	} else {
		items = handler.itemStore.GetItems()
	}

	if sortBy == "price" {
		sort.Slice(items, func(i, j int) bool {
			return items[i].Price > items[j].Price
		})
	}

	writer.Header().Set("Cache-Control", "public, max-age=60")
	writeJson(writer, http.StatusOK, items)
}

func (handler *Handler) GetItemById(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	idStr := path.Base(request.URL.Path)
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{"error": "invalid ID format, must be an integer"})
		return
	}

	if cached := handler.cache.GetItem(id); cached != nil {
		writer.Header().Set("X-Cache", "HIT")
		writeJson(writer, http.StatusOK, cached)
		return
	}

	item := handler.itemStore.GetItemById(id)
	if item == nil {
		writeJson(writer, http.StatusNotFound, map[string]string{"error": "item not found"})
		return
	}

	handler.cache.SetItem(item) // populate cache for next time
	writer.Header().Set("X-Cache", "MISS")
	writeJson(writer, http.StatusOK, item)
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func hashBody(body []byte) string {
	hash := sha256.Sum256(body)
	return hex.EncodeToString(hash[:])
}

/*
	type CreateOrderRequest struct {
		UserId int `json:"user_id"`
	}
*/
func (handler *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "POST" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := request.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": "missing Idempotency-Key header",
		})
		return
	}

	bodyBytes, err := io.ReadAll(request.Body)
	if err != nil {
		writeJson(writer, http.StatusBadRequest, map[string]string{
			"error": "failed to read request body",
		})
		return
	}
	bodyHash := hashBody(bodyBytes)

	// idempotency now lives in the DB
	if record := handler.itemStore.GetIdempotencyRecord(idempotencyKey); record != nil {
		if time.Now().Before(record.ExpiresAt) {
			if record.BodyHash != bodyHash {
				writeJson(writer, http.StatusConflict, map[string]string{
					"error": "idempotency key was already used with a different request body",
				})
				return
			}
			writer.WriteHeader(record.StatusCode)
			writer.Write(record.Body)
			return
		}
		//if expired, treat this as a fresh request
	}

	userID, ok := middleware.UserIDFromContext(request)
	if !ok {
		writeJson(writer, http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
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

		handler.itemStore.SaveIdempotencyRecord(&models.IdempotencyRecord{
			Key:        idempotencyKey,
			StatusCode: http.StatusPaymentRequired,
			Body:       body,
			BodyHash:   bodyHash,
			ExpiresAt:  time.Now().Add(24 * time.Hour),
		})

		writer.WriteHeader(http.StatusPaymentRequired)
		writer.Write(body)
		return
	}

	//homework4
	newOrder := handler.itemStore.CreateOrder(userID, lineItems, total, "paid")
	if newOrder == nil {
		writeJson(writer, http.StatusConflict, map[string]string{
			"error": "one or more items went out of stock, order not placed",
		})
		return
	}

	handler.itemStore.DeleteUserCart(userID)

	body, err := json.Marshal(newOrder)
	if err != nil {
		http.Error(
			writer,
			"failed to encode order",
			http.StatusInternalServerError,
		)
		return
	}

	handler.itemStore.SaveIdempotencyRecord(&models.IdempotencyRecord{
		Key:        idempotencyKey,
		StatusCode: http.StatusCreated,
		Body:       body,
		BodyHash:   bodyHash,
		ExpiresAt:  time.Now().Add(24 * time.Hour),
	})

	writer.WriteHeader(http.StatusCreated)
	writer.Write(body)
}

func (handler *Handler) GetOrdersByUserId(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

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
	writeJson(writer, http.StatusOK, orders)
}

func ProcessPaymentWithRetry() error {
	delay := time.Millisecond * 100
	var err error
	for i := range 3 {
		err = nil
		if rand.Intn(100) > 50 {
			err = fmt.Errorf("payment failed")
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

func (handler *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r)
	if !ok {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		return
	}

	var req dtos.CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if handler.itemStore.GetUserCart(userID) != nil {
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
		UserID:         userID,
		Items:          orderItems,
		LastActivityAt: time.Now(),
	}

	handler.itemStore.CreateUserCart(userCart)
	writeJson(w, http.StatusCreated, userCart)
}

func (handler *Handler) GetUserCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r)
	if !ok {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
	if cart == nil {
		emptyCart := &models.Cart{
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(w, http.StatusOK, emptyCart)
		return
	}

	writeJson(w, http.StatusOK, cart)
}

func (handler *Handler) UpdateUserCartItemQuantity(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userID, ok := middleware.UserIDFromContext(r)
	if !ok {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		return
	}
	itemIDStr := r.PathValue("id")
	itemID, err := strconv.Atoi(itemIDStr)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	var req dtos.UpdateCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if req.Quantity <= 0 {
		http.Error(w, "quantity must be greater than 0", http.StatusBadRequest)
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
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
		userID,
		itemID,
		req.Quantity,
	)

	writeJson(w, http.StatusOK, updatedCart)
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

	userID, ok := middleware.UserIDFromContext(r)
	if !ok {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthenticated"})
		return
	}

	cart := handler.itemStore.GetUserCart(userID)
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

	handler.itemStore.RemoveCartItem(userID, itemID)

	w.WriteHeader(http.StatusNoContent)
}

// Signup Homework2 asks for username + password (text, but passwords are always bcrypt-hashed)
// or the database
func (handler *Handler) Signup(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req dtos.SignupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	if req.Username == "" || req.Password == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "username and password are required"})
		return
	}

	if handler.itemStore.GetUserByUsername(req.Username) != nil {
		writeJson(w, http.StatusConflict, map[string]string{"error": "username already taken"})
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to hash password"})
		return
	}

	user := handler.itemStore.CreateUser(req.Username, string(hashed), req.FirstName, req.LastName)
	if user == nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to create user"})
		return
	}

	// user.Password is tagged `json:"-"` in the model, so the hash never
	// gets serialized back to the client.
	writeJson(w, http.StatusCreated, user)
}

func (handler *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dtos.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "invalid request body"})
		return
	}

	user := handler.itemStore.GetUserByUsername(req.Username)
	if user == nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)) != nil {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid username or password"})
		return
	}

	accessToken, expiresAt, err := handler.auth.GenerateAccessToken(user.ID)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}
	refreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate refresh token"})
		return
	}
	if err := handler.itemStore.SaveRefreshToken(&models.RefreshToken{
		UserID: user.ID, Token: refreshToken, ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist refresh token"})
		return
	}

	writeJson(w, http.StatusOK, models.TokenPairResponse{
		AccessToken: accessToken, RefreshToken: refreshToken,
		ExpiresIn: int(time.Until(expiresAt).Seconds()),
	})
}

func (handler *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// GETs conventionally carry no body, so the token comes in as a query param.
	refreshTokenStr := r.URL.Query().Get("refresh_token")
	if refreshTokenStr == "" {
		writeJson(w, http.StatusBadRequest, map[string]string{"error": "missing refresh_token"})
		return
	}

	stored := handler.itemStore.GetRefreshToken(refreshTokenStr)
	if stored == nil || !stored.Active || time.Now().After(stored.ExpiresAt) {
		writeJson(w, http.StatusUnauthorized, map[string]string{"error": "invalid, revoked, or expired refresh token"})
		return
	}

	// rotation: burn the old token so it can't be replayed if it was stolen
	if err := handler.itemStore.DeactivateRefreshToken(stored.Token); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to rotate token"})
		return
	}

	accessToken, expiresAt, err := handler.auth.GenerateAccessToken(stored.UserID)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate token"})
		return
	}
	newRefreshToken, err := auth.GenerateRefreshToken()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to generate refresh token"})
		return
	}
	if err := handler.itemStore.SaveRefreshToken(&models.RefreshToken{
		UserID: stored.UserID, Token: newRefreshToken, ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}); err != nil {
		writeJson(w, http.StatusInternalServerError, map[string]string{"error": "failed to persist refresh token"})
		return
	}

	writeJson(w, http.StatusOK, models.TokenPairResponse{
		AccessToken: accessToken, RefreshToken: newRefreshToken,
		ExpiresIn: int(time.Until(expiresAt).Seconds()),
	})
}
