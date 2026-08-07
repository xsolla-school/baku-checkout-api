package handlers

import (
	"checkout-api/dto"
	"checkout-api/store/cache"
	"crypto/rand"
	"encoding/hex"
	"golang.org/x/crypto/bcrypt"
	"net/mail"
	"sort"
	"strings"
	"time"

	//"checkout-api/dto"
	"checkout-api/models"
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
	"net/http"
	"os"
	"strconv"
)

type ItemStore interface {
	GetItems(ctx context.Context) ([]*models.Item, error)
	GetItem(ctx context.Context, id int) (*models.Item, error)
	//CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) *models.Order
	//GetOrdersByUserId(ctx context.Context, userId int) ([]*models.Order, error)
	GetOrdersByUserId(ctx context.Context, userId int) ([]*models.Order, error)
	CreateUserCart(ctx context.Context, cart *models.Cart)
	GetUserCart(ctx context.Context, userID int) *models.Cart
	DeleteUserCart(ctx context.Context, userID int)
	UpdateQuantityItemFromUsersCart(ctx context.Context, userID int, itemId int, quantity int) bool
	IncreaseItemStock(ctx context.Context, itemId int, size int)
	NewUser(ctx context.Context, email, password string) (*models.User, error)
	GetUserByEmail(ctx context.Context, email string) (*models.User, error)
	AddRefreshToken(ctx context.Context, token string, userId int)
	CreateIdempotencyRecord(ctx context.Context, idempotency_key string, order_id int) error
	GetUserByRefreshToken(ctx context.Context, token string) (int, error)
	RemoveRefreshToken(ctx context.Context, token string)
	//GetIdempotencyRecord(key string) *models.IdempotencyRecord
	//CreateIdempotencyRecord(key string, record *models.IdempotencyRecord)
	//DeleteIdempotencyRecord(key string)
}

type Handler struct {
	itemStore ItemStore
	cache     cache.Storage
}

var SigningSecret string = os.Getenv("SIGNING_SECRET")

func NewHandler(itemStore ItemStore, cacheStorage cache.Storage) *Handler {
	return &Handler{
		itemStore: itemStore,
		cache:     cacheStorage,
	}
}

func writeJson(writer http.ResponseWriter, statusCode int, data any) {
	writer.Header().Add("Content-Type", "application/json")
	writer.WriteHeader(statusCode)
	json.NewEncoder(writer).Encode(data)
}

func (h *Handler) GetItems(writer http.ResponseWriter, request *http.Request) {
	if request.Method != "GET" {
		http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
			http.StatusMethodNotAllowed)
		return
	}
	category := request.URL.Query().Get("category")
	sortByPrice := request.URL.Query().Get("sort")
	items, _ := h.itemStore.GetItems(request.Context())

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
	item, err := h.cache.ItemStore.Get(request.Context(), int64(idInt))
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
		return
	}
	// Cache hit
	if item != nil {
		writeJson(writer, http.StatusOK, item)
		return
	}

	//our db
	item, _ = h.itemStore.GetItem(request.Context(), idInt)
	if item == nil {
		http.Error(writer, fmt.Sprintf("item with id %d not found", idInt), http.StatusNotFound)
		return
	}
	_ = h.cache.ItemStore.Set(request.Context(), item)

	writeJson(writer, http.StatusOK, item)
}

//func (h *Handler) CreateOrder(writer http.ResponseWriter, request *http.Request) {
//	if request.Method != "POST" {
//		http.Error(writer, "This method is not allowed",
//			http.StatusMethodNotAllowed)
//		return
//	}
//	var req dto.CreateOrderRequest
//	//type CreateOrderRequest struct {
//	//	UserID int `json:"user_id"`
//	//	Items  []struct {
//	//		ItemId   int `json:"item_id"`
//	//		Quantity int `json:"quantity"`
//	//	} `json:"items"`
//	//}
//
//	err := json.NewDecoder(request.Body).Decode(&req)
//	if err != nil {
//		http.Error(writer, "Invalid JSON", http.StatusBadRequest)
//		return
//	}
//	price := 0
//
//	lineItems := []models.LineItem{}
//
//	for _, lineItem := range req.Items {
//		item, _ := h.itemStore.GetItem(request.Context(), lineItem.ItemId)
//		if item == nil {
//			http.Error(writer, "Item not found", http.StatusBadRequest)
//			return
//		}
//		if lineItem.Quantity <= 0 {
//			http.Error(writer, "Quantity must be greater than 0 and different than 0", http.StatusBadRequest)
//			return
//		}
//		price += item.Price * lineItem.Quantity
//
//		lineItems = append(lineItems, models.LineItem{
//			ItemID:   item.ID,
//			Quantity: lineItem.Quantity,
//			Price:    item.Price,
//		})
//
//	}
//
//	createdOrder := h.itemStore.CreateOrder(
//		request.Context(),
//		req.UserID,
//		lineItems,
//		price,
//		"paid",
//	)
//
//	writer.Header().Set("Content-Type", "application/json")
//	writer.WriteHeader(http.StatusCreated)
//
//	err = json.NewEncoder(writer).Encode(createdOrder)
//	if err != nil {
//		http.Error(writer, err.Error(), http.StatusInternalServerError)
//		return
//	}
//
//}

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

	order, err := h.itemStore.GetOrdersByUserId(request.Context(), idInt)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusInternalServerError)
	}
	if order == nil {
		http.Error(writer, fmt.Sprintf("order with id %d not found", idInt), http.StatusNotFound)
	}
	writeJson(writer, http.StatusOK, order)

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

	if h.itemStore.GetUserCart(r.Context(), req.UserID) != nil {
		http.Error(w, "cart already exists", http.StatusConflict)
		return
	}

	if len(req.Items) == 0 {
		http.Error(w, "can't create empty cart", http.StatusBadRequest)
		return
	}

	orderItems := make([]models.LineItem, 0, len(req.Items))
	for _, item := range req.Items {
		storeItem, _ := h.itemStore.GetItem(r.Context(), item.ItemID)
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

	h.itemStore.CreateUserCart(r.Context(), userCart)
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

	cart := h.itemStore.GetUserCart(r.Context(), userID)
	//if time.Since(cart.Activity) > 30*time.Minute {
	//	h.itemStore.DeleteUserCart(userID)
	//	return
	//}

	if cart == nil {
		emptyCart := &models.Cart{
			ID:     "",
			UserID: userID,
			Items:  []models.LineItem{},
		}
		writeJson(w, http.StatusOK, emptyCart)
		return
	}
	cart.Activity = time.Now()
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
	userCart := h.itemStore.UpdateQuantityItemFromUsersCart(r.Context(), req.UserID, idInt, req.Quantity)
	//if userCart == nil {
	//	http.Error(w, "cart not found", http.StatusNotFound)
	//	return
	//}

	//for i, _ := range userCart.Items {
	//	if userCart.Items[i].ItemID != idInt {
	//		continue
	//	}
	//	userCart.Items[i].Quantity = req.Quantity
	//	itemPrice, err := h.itemStore.GetItem(r.Context(), userCart.Items[i].ItemID)
	//	if err != nil {
	//		http.Error(w, "item not found", http.StatusNotFound)
	//	}
	//	userCart.Items[i].Price = itemPrice.Price
	//	break
	//}

	//userCart = &models.Cart{
	//	ID:     userCart.ID,
	//	UserID: userCart.UserID,
	//	Items:  userCart.Items,
	//}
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
	userCart := h.itemStore.GetUserCart(r.Context(), req.UserID)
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
			h.itemStore.DeleteUserCart(r.Context(), userCart.UserID)
		}
	}
	userCart.Activity = time.Now()
	w.WriteHeader(204)
	return

}

func (h *Handler) IncreaseItemStock(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPatch {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.UpdateStockRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
	}
	if req.Stock <= 0 {
		http.Error(w, "stock must be greater than or equal to 0", http.StatusBadRequest)
		return
	}
	param := chi.URLParam(r, "id")
	itemId, err := strconv.Atoi(param)
	if err != nil {
		http.Error(w, "invalid item id", http.StatusBadRequest)
		return
	}

	h.itemStore.IncreaseItemStock(r.Context(), itemId, req.Stock)
}

func (h *Handler) SignUp(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	_, err := mail.ParseAddress(req.Email)
	if err != nil {
		writeJson(w, http.StatusUnprocessableEntity, dto.ErrorMessageResponse{
			Message: "invalid email",
		})
		return
	}

	pwlen := len(req.Password)
	// validate password
	if pwlen < 12 || pwlen > 25 {
		writeJson(w, http.StatusUnprocessableEntity, dto.ErrorMessageResponse{
			Message: "password is too short or too long",
		})
		return
	}

	//hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	_, err = h.itemStore.NewUser(r.Context(), req.Email, req.Password)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

}

func (h *Handler) SignIn(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.AuthRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	user, err := h.itemStore.GetUserByEmail(r.Context(), req.Email)
	if err != nil {
		writeJson(w, http.StatusBadRequest, dto.ErrorMessageResponse{
			Message: "This user doesn't exist",
		})
	}
	err = bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(req.Password))
	if err != nil {
		writeJson(w, http.StatusBadRequest, dto.ErrorMessageResponse{
			Message: "Password is incorrect",
		})
		return
	}
	//issue jwt
	//fifteenAfter := time.Now().Add(15 * time.Minute)
	//token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
	//	ExpiresAt: jwt.NewNumericDate(fifteenAfter),
	//	Subject:   strconv.Itoa(user.ID),
	//	IssuedAt:  jwt.NewNumericDate(time.Now()),
	//})
	//signedString, err := token.SignedString([]byte(SigningSecret))
	//if err != nil {
	//	fmt.Printf("cannot generate signed string %q", err.Error())
	//	http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	//	return
	//}
	signedString, err := generateAccessToken(user.ID)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, dto.ErrorMessageResponse{
			Message: "Internal Server Error",
		})
	}

	//b := make([]byte, 32)
	//
	//_, err = rand.Read(b)
	//if err != nil {
	//	return
	//}
	//refresh_token := hex.EncodeToString(b)
	refresh_token, err := h.generateRefreshToken()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, dto.ErrorMessageResponse{
			Message: "Internal Server Error",
		})
	}
	h.itemStore.AddRefreshToken(r.Context(), refresh_token, user.ID)
	writeJson(w, http.StatusOK, dto.AuthResponse{
		JWT:          signedString,
		RefreshToken: refresh_token,
	})
}

func (h *Handler) Refresh(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var req dto.RefreshTokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}
	//refreshTokenGoturduk->yoxla dbde buna aid user varmi?
	userId, err := h.itemStore.GetUserByRefreshToken(r.Context(), req.RefreshToken)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, dto.ErrorMessageResponse{
			Message: "Internal Server Error",
		})
		return
	}
	if userId == 0 {
		writeJson(w, http.StatusUnauthorized, dto.ErrorMessageResponse{
			Message: "Refresh token doesn't exist",
		})
		return
	}

	accessToken, err := generateAccessToken(userId)
	if err != nil {
		writeJson(w, http.StatusInternalServerError, dto.ErrorMessageResponse{
			Message: "Internal Server Error",
		})
		return
	}
	refreshToken, err := h.generateRefreshToken()
	if err != nil {
		writeJson(w, http.StatusInternalServerError, dto.ErrorMessageResponse{
			Message: "Internal Server Error",
		})
		return
	}
	h.itemStore.AddRefreshToken(r.Context(), refreshToken, userId)
	h.itemStore.RemoveRefreshToken(r.Context(), refreshToken)

	writeJson(w, http.StatusOK, dto.AuthResponse{
		JWT:          accessToken,
		RefreshToken: refreshToken,
	})
}

// fuction for generating access_token
func generateAccessToken(id int) (string, error) {
	fifteenAfter := time.Now().Add(15 * time.Minute)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		ExpiresAt: jwt.NewNumericDate(fifteenAfter),
		Subject:   strconv.Itoa(id),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
	})
	signedString, err := token.SignedString([]byte(SigningSecret))
	if err != nil {
		fmt.Printf("cannot generate signed string %q", err.Error())
		return "", err
	}
	return signedString, nil
}

// function for generating refresh_token
func (h *Handler) generateRefreshToken() (string, error) {
	b := make([]byte, 32)

	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	refresh_token := hex.EncodeToString(b)
	return refresh_token, nil
}

//func mockProcessPayment(amount int) dto.PaymentResult {
//	backoff := 100 * time.Millisecond
//	for attempt := 1; attempt <= 4; attempt++ {
//		if amount <= 0 || amount >= 1000000 {
//			return dto.PaymentResult{
//				Success: false,
//				Error:   "Invalid amount",
//			}
//		}
//		if rand.Intn(2) == 1 {
//			return dto.PaymentResult{
//				Success:       true,
//				TransactionID: fmt.Sprintf("txn_%d", time.Now().UnixNano()),
//			}
//		}
//		fmt.Printf("Attempt %d failed\n", attempt)
//		if attempt == 4 {
//			break
//		}
//		time.Sleep(backoff)
//		backoff *= 2
//	}
//
//	return dto.PaymentResult{
//		Success: false,
//		Error:   "Payment failed after retries",
//	}
//}
//
//func (h *Handler) PlaceOrder(w http.ResponseWriter, r *http.Request) {
//	if r.Method != http.MethodPost {
//		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
//		return
//	}
//	var req dto.CreatePlaceHolderRequest
//	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
//		http.Error(w, "invalid request body", http.StatusBadRequest)
//		return
//	}
//	userID := req.UserID
//
//	if userID == 0 || userID < 0 {
//		http.Error(w, "invalid user id", http.StatusBadRequest)
//		return
//	}
//
//	idempotencyKey := r.Header.Get("Idempotency-Key")
//	if idempotencyKey == "" {
//		http.Error(w, "missing idempotency key", http.StatusBadRequest)
//		return
//	}
//
//	record := h.itemStore.GetIdempotencyRecord(idempotencyKey)
//
//	if record != nil {
//		if req.UserID != record.Response.UserID {
//			http.Error(w, "idempotency key is same with different request bodies", http.StatusConflict)
//			return
//		}
//		if time.Since(record.CreatedAt) < 24*time.Hour {
//			writeJson(w, http.StatusCreated, record.Response)
//			return
//		} else {
//			h.itemStore.DeleteIdempotencyRecord(idempotencyKey)
//		}
//	}
//
//	cart := h.itemStore.GetUserCart(userID)
//	if cart == nil {
//		http.Error(w, "cart not found", http.StatusNotFound)
//		return
//	}
//
//	order := &models.Order{
//		UserID:     userID,
//		Items:      cart.Items,
//		TotalPrice: 0,
//		Status:     "paid",
//	}
//
//	for _, item := range cart.Items {
//		order.TotalPrice += item.Price
//	}
//	payment := mockProcessPayment(order.TotalPrice)
//	if payment.Success != true {
//		http.Error(w, "payment failed", http.StatusInternalServerError)
//	}
//	order = h.itemStore.CreateOrder(
//		order.UserID,
//		order.Items,
//		order.TotalPrice,
//		order.Status,
//	)
//	err := h.itemStore.CreateIdempotencyRecord(r.Context(), idempotencyKey, order.ID)
//	if err != nil {
//		writeJson(w, http.StatusInternalServerError, order)
//	}
//
//	h.itemStore.DeleteUserCart(userID)
//	writeJson(w, http.StatusCreated, order)
//}
