package handlers

import (
	"checkout-api/store"
	"checkout-api/utils"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"checkout-api/models"

	"github.com/golang-jwt/jwt/v5"
	"github.com/jackc/pgx/v5"
	"golang.org/x/crypto/bcrypt"
)

// ItemStore defines the data operations the handler needs.
type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	// TODO: refactor all methods to receive an extra context. Context as the first argument and return a second value of error type
	GetItem(ctx context.Context, id int) (*models.Item, error)
	CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error)
	CreateUserCart(ctx context.Context, cart *models.Cart) (*models.Cart, error)
	GetUserCart(ctx context.Context, userID int) (*models.Cart, error)
	DeleteUserCart(ctx context.Context, userID int) error
	UpdateCartItem(ctx context.Context, userID int, itemID int, quantity int) (bool, error)
	RemoveCartItem(ctx context.Context, userID int, itemID int) (bool, error)
	SignUp(ctx context.Context, username string, password string) error
	GetIdempotencyRecord(ctx context.Context, key string) (*models.IdempotencyRecord, error)
	SaveIdempotencyRecord(ctx context.Context, key string, rec *models.IdempotencyRecord) error
	CheckIfEnoughItem(ctx context.Context, itemID int, quantity int) (bool, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	SaveRefreshToken(ctx context.Context, userID int, token string, expiry time.Time) error
	GetRefreshToken(ctx context.Context, token string) (*models.RefreshToken, error)
	DeleteRefreshToken(ctx context.Context, token string) error
}

type ReviewStore interface {
	GetReviewByID(ctx context.Context, id string) (*models.Review, error)
	CreateReview(ctx context.Context, review *models.Review) error
	UpdateReview(ctx context.Context, id string, updatedReview *models.Review) error
	DeleteReview(ctx context.Context, id string) error
}

// Handler holds dependencies for HTTP handlers.
type Handler struct {
	store      ItemStore
	mongoStore ReviewStore
}

// NewHandler creates a Handler with the given store.
func NewHandler(s ItemStore, ms ReviewStore) *Handler {
	return &Handler{
		store:      s,
		mongoStore: ms,
	}
}

// CreateOrderRequest is the payload for POST /orders.
type CreateOrderRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type CreateUserCartRequest struct {
	UserID int `json:"user_id"`
	Items  []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type AddItemToCartRequest struct {
	Items []struct {
		ItemID   int `json:"item_id"`
		Quantity int `json:"quantity"`
	} `json:"items"`
}

type UpdateCartItemRequest struct {
	UserID   int `json:"user_id"`
	Quantity int `json:"quantity"`
}

type RemoveCartItemRequest struct {
	UserID int `json:"user_id"`
}

type GetUserCartRequest struct {
	UserID int `json:"user_id"`
}

type CreateOrderFromCartRequest struct {
	UserID int `json:"user_id"`
}

type SignUpRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// PaymentResult represents a response from the payment provider.
type PaymentResult struct {
	Success       bool   `json:"success"`
	TransactionID string `json:"transaction_id,omitempty"`
	Error         string `json:"error,omitempty"`
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

var jwtSecret = []byte(os.Getenv("SIGNING_SECRET"))

// mockProcessPayment simulates a payment provider call.
func mockProcessPayment(amount int) PaymentResult {
	if amount > 0 && amount < 1000000 {
		return PaymentResult{
			Success:       true,
			TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
		}
	}
	return PaymentResult{
		Success: false,
		Error:   "Payment declined",
	}
}

func (h *Handler) CreateUserCartAndAddItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	authorizationHeaderStr := r.Header.Get("Authorization")
	if authorizationHeaderStr == "" {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	scheme := "bearer "
	if len(authorizationHeaderStr) < len(scheme) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userScheme := authorizationHeaderStr[:len(scheme)] // BeArER
	if !strings.EqualFold(scheme, userScheme) {
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userJWT := authorizationHeaderStr[len(scheme):]
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(
		userJWT,
		&claims,
		func(t *jwt.Token) (any, error) {
			return []byte(os.Getenv("SIGNING_SECRET")), nil
		},
		jwt.WithValidMethods([]string{"HS256"}),
	)
	if err != nil {
		fmt.Printf("failed to parse jwt %q", err.Error())
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}
	userID, err := strconv.Atoi(claims.Subject)
	if err != nil {
		fmt.Printf("failed to parse jwt %q", err.Error())
		http.Error(w, "Unauthorized", http.StatusUnauthorized)
		return
	}

	var req CreateUserCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Item not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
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
		UserID: userID,
		Items:  orderItems,
	}

	cart, err := h.store.CreateUserCart(r.Context(), userCart)
	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			http.Error(w, "user not found", http.StatusNotFound)
			return
		}
		if errors.Is(err, store.ErrCartAlreadyExists) {
			writeJSON(w, http.StatusConflict, cart)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	writeJSON(w, http.StatusCreated, cart)

}

func (h *Handler) UpdateCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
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

	isUpdated, err := h.store.UpdateCartItem(r.Context(), req.UserID, itemID, req.Quantity)
	if !isUpdated {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)
		case errors.Is(err, store.ErrCartNotFound):
			http.Error(w, "cart not found", http.StatusNotFound)
		case errors.Is(err, store.ErrItemNotFound):
			http.Error(w, "item not found", http.StatusNotFound)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) RemoveCartItem(w http.ResponseWriter, r *http.Request) {
	pathParts := strings.Split(r.URL.Path, "/")
	if len(pathParts) < 5 {
		http.Error(w, "invalid path", http.StatusBadRequest)
		return
	}

	itemID, err := strconv.Atoi(pathParts[4])
	if err != nil {
		http.Error(w, "invalid item ID", http.StatusBadRequest)
		return
	}

	var req RemoveCartItemRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	isRemoved, err := h.store.RemoveCartItem(r.Context(), req.UserID, itemID)
	if !isRemoved {
		switch {
		case errors.Is(err, store.ErrUserNotFound):
			http.Error(w, "user not found", http.StatusNotFound)
		case errors.Is(err, store.ErrCartNotFound):
			http.Error(w, "cart not found", http.StatusNotFound)
		case errors.Is(err, store.ErrItemNotFound):
			http.Error(w, "item not found", http.StatusNotFound)
		default:
			http.Error(w, "internal server error", http.StatusInternalServerError)
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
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

	cart, err := h.store.GetUserCart(r.Context(), userID)
	if cart == nil {
		if errors.Is(err, store.ErrCartNotFound) {
			http.Error(w, "cart not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, cart)
}

func (h *Handler) CreateOrderFromCart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idempotencyKey := r.Header.Get("Idempotency-Key")
	if idempotencyKey == "" {
		http.Error(w, "Idempotency-Key header is required", http.StatusBadRequest)
		return
	}
	var req CreateOrderFromCartRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	compositeKey := fmt.Sprintf("%d:%s", req.UserID, idempotencyKey)

	record, err := h.store.GetIdempotencyRecord(r.Context(), compositeKey)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if record != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(record.StatusCode)
		w.Write(record.Response)
		return
	}

	cart, err := h.store.GetUserCart(r.Context(), req.UserID)
	if cart == nil {
		writeJSON(w, http.StatusOK, map[string]string{"message": "no cart exists for this user"})
		return
	}
	if len(cart.Items) == 0 {
		http.Error(w, "cart is empty", http.StatusBadRequest)
		return
	}
	total := 0
	for _, item := range cart.Items {
		isStockEnough, err := h.store.CheckIfEnoughItem(r.Context(), item.ItemID, item.Quantity)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		if !isStockEnough {
			http.Error(w, "quantity of item is larger than stock", http.StatusBadRequest)
			return
		}
		total += item.Price * item.Quantity
	}
	paymentResult := mockProcessPayment(total)
	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}
	order, err := h.store.CreateOrder(r.Context(), req.UserID, cart.Items, total, status)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	if paymentResult.Success {
		err := h.store.DeleteUserCart(r.Context(), req.UserID)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	}

	responseData := map[string]any{
		"order":   order,
		"payment": paymentResult,
	}
	responseBody, _ := json.Marshal(responseData)
	statusCode := http.StatusCreated
	if !paymentResult.Success {
		statusCode = http.StatusPaymentRequired
	}
	idempotencyRecord := &models.IdempotencyRecord{
		Response:   responseBody,
		StatusCode: statusCode,
		Expiry:     time.Now().Add(24 * time.Hour),
	}
	_ = h.store.SaveIdempotencyRecord(r.Context(), compositeKey, idempotencyRecord)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	w.Write(responseBody)
}

// GetItems handles GET /items — returns all available items.
func (h *Handler) GetItems(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	items, err := h.store.GetItems(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, nil)
		return
	}

	writeJSON(w, http.StatusOK, items)
	return
}

// GetItemByID handles GET /items/{id} — returns a single item.
func (h *Handler) GetItemByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := strings.TrimPrefix(r.URL.Path, "/items/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid item ID", http.StatusBadRequest)
		return
	}

	item, err := h.store.GetItem(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			http.Error(w, "Item not found", http.StatusNotFound)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, item)
}

// CreateOrder handles POST /orders — creates an order with mock payment.
func (h *Handler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	total := 0
	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, err := h.store.GetItem(r.Context(), item.ItemID)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Item not found", http.StatusNotFound)
				return
			}
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}
		itemTotal := storeItem.Price * item.Quantity
		total += itemTotal
		orderItems = append(orderItems, models.LineItem{
			ItemID:   item.ItemID,
			Quantity: item.Quantity,
			Price:    storeItem.Price,
		})
	}
	paymentResult := mockProcessPayment(total)

	status := "paid"
	if !paymentResult.Success {
		status = "failed"
	}
	order, err := h.store.CreateOrder(r.Context(), req.UserID, orderItems, total, status)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	if paymentResult.Success {
		writeJSON(w, http.StatusCreated, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	} else {
		writeJSON(w, http.StatusPaymentRequired, map[string]any{
			"order":   order,
			"payment": paymentResult,
		})
	}
}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	var req SignUpRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	email := req.Email
	password := req.Password
	err := h.store.SignUp(r.Context(), email, password)
	if err != nil {
		if errors.Is(err, store.ErrUsernameTaken) {
			http.Error(w, "username taken", http.StatusConflict)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
	}
}

func (h *Handler) CreateReview(w http.ResponseWriter, r *http.Request) {
	var review models.Review
	if err := json.NewDecoder(r.Body).Decode(&review); err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if err := h.mongoStore.CreateReview(r.Context(), &review); err != nil {
		http.Error(w, "failed to create review", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(review)
}

func (h *Handler) UpdateReview(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/reviews/")
	if id == "" {
		http.Error(w, "review ID is required", http.StatusBadRequest)
		return
	}
	var updatedReview models.Review
	if err := json.NewDecoder(r.Body).Decode(&updatedReview); err != nil {
		http.Error(w, "invalid request payload", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	if err := h.mongoStore.UpdateReview(r.Context(), id, &updatedReview); err != nil {
		if err.Error() == "review not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "failed to update review", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) DeleteReview(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/reviews/")
	if id == "" {
		http.Error(w, "review ID is required", http.StatusBadRequest)
		return
	}
	if err := h.mongoStore.DeleteReview(r.Context(), id); err != nil {
		if err.Error() == "review not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "failed to delete review", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) GetReviewByID(w http.ResponseWriter, r *http.Request) {
	id := strings.TrimPrefix(r.URL.Path, "/reviews/")
	if id == "" {
		http.Error(w, "review ID is required", http.StatusBadRequest)
		return
	}
	review, err := h.mongoStore.GetReviewByID(r.Context(), id)
	if err != nil {
		if err.Error() == "review not found" {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(review)
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
	var req LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	user, err := h.store.GetUserByEmail(r.Context(), req.Email)
	if err != nil || user == nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password))
	if err != nil {
		http.Error(w, "invalid email or password", http.StatusUnauthorized)
		return
	}
	claims := jwt.MapClaims{
		"sub": user.Email,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	accessTokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	refreshTokenString, err := utils.GenerateSecureToken(32)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	refreshExpiry := time.Now().Add(7 * 24 * time.Hour)
	err = h.store.SaveRefreshToken(r.Context(), user.ID, refreshTokenString, refreshExpiry)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	resp := LoginResponse{
		AccessToken:  accessTokenString,
		RefreshToken: refreshTokenString,
	}
	writeJSON(w, http.StatusOK, resp)
}

func (h *Handler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	if req.RefreshToken == "" {
		http.Error(w, "refresh token is required", http.StatusBadRequest)
		return
	}
	storedToken, err := h.store.GetRefreshToken(r.Context(), req.RefreshToken)
	if err != nil || storedToken == nil {
		http.Error(w, "invalid or expired refresh token", http.StatusUnauthorized)
		return
	}
	if storedToken.Expiry.Before(time.Now()) {
		_ = h.store.DeleteRefreshToken(r.Context(), req.RefreshToken)
		http.Error(w, "refresh token expired, please log in again", http.StatusUnauthorized)
		return
	}
	err = h.store.DeleteRefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	claims := jwt.MapClaims{
		"sub": storedToken.UserID,
		"exp": time.Now().Add(15 * time.Minute).Unix(),
		"iat": time.Now().Unix(),
	}
	jwtToken := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	newAccessTokenString, err := jwtToken.SignedString(jwtSecret)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	newRefreshTokenString, err := utils.GenerateSecureToken(32)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	newExpiry := time.Now().Add(7 * 24 * time.Hour)
	err = h.store.SaveRefreshToken(r.Context(), storedToken.UserID, newRefreshTokenString, newExpiry)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}
	resp := TokenResponse{
		AccessToken:  newAccessTokenString,
		RefreshToken: newRefreshTokenString,
	}
	writeJSON(w, http.StatusOK, resp)
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
