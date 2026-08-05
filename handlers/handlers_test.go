package handlers

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"checkout-api/models"
	"checkout-api/store"
)

func TestGetItems(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "GET returns items",
			method:     http.MethodGet,
			wantStatus: http.StatusOK,
			wantBody:   "Laptop",
		},
		{
			name:       "POST not allowed",
			method:     http.MethodPost,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/items", nil)
			w := httptest.NewRecorder()

			h.GetItems(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestGetItemByID(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid item",
			method:     http.MethodGet,
			path:       "/items/1",
			wantStatus: http.StatusOK,
			wantBody:   "Laptop",
		},
		{
			name:       "item not found",
			method:     http.MethodGet,
			path:       "/items/999",
			wantStatus: http.StatusNotFound,
		},
		{
			name:       "invalid ID",
			method:     http.MethodGet,
			path:       "/items/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			path:       "/items/1",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			h.GetItemByID(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestGetUserCart(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		userID     string
		setupCart  bool
		wantStatus int
		wantBody   string
	}{
		{
			name:       "cart does not exist - returns empty cart",
			method:     http.MethodGet,
			userID:     "1",
			setupCart:  false,
			wantStatus: http.StatusOK,
			wantBody:   `"id":"","user_id":1,"items":[]`,
		},
		{
			name:       "cart exists - returns cart with items",
			method:     http.MethodGet,
			userID:     "1",
			setupCart:  true,
			wantStatus: http.StatusOK,
			wantBody:   `"user_id":1,"items":[{"item_id":1`,
		},
		{
			name:       "missing user ID header",
			method:     http.MethodGet,
			userID:     "",
			setupCart:  false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid user ID header",
			method:     http.MethodGet,
			userID:     "invalid",
			setupCart:  false,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			userID:     "1",
			setupCart:  false,
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.NewInMemStore()
			h := NewHandler(s)

			if tt.setupCart {
				createReq := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(`{"user_id":1,"items":[{"item_id":1,"quantity":2}]}`))
				createReq.Header.Set("Content-Type", "application/json")
				createW := httptest.NewRecorder()
				h.CreateUserCartAndAddItems(createW, createReq)
			}

			req := httptest.NewRequest(tt.method, "/user/cart", nil)
			if tt.userID != "" {
				req.Header.Set("X-User-ID", tt.userID)
			}
			w := httptest.NewRecorder()

			h.GetUserCart(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestCreateOrder(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid order",
			method:     http.MethodPost,
			body:       `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`,
			wantStatus: http.StatusCreated,
			wantBody:   `"status":"paid"`,
		},
		{
			name:       "invalid item",
			method:     http.MethodPost,
			body:       `{"user_id":1,"items":[{"item_id":999,"quantity":1}]}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "not found",
		},
		{
			name:       "empty body",
			method:     http.MethodPost,
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.NewInMemStore()
			h := NewHandler(s)

			req := httptest.NewRequest(tt.method, "/orders", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.CreateOrder(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestSignUp(t *testing.T) {
	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid sign up",
			method:     http.MethodPost,
			body:       `{"username":"alice","password":"secret"}`,
			wantStatus: http.StatusCreated,
			wantBody:   `"username":"alice"`,
		},
		{
			name:       "empty body",
			method:     http.MethodPost,
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing fields",
			method:     http.MethodPost,
			body:       `{"username":"","password":""}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			body:       "",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.NewInMemStore()
			h := NewHandler(s)

			req := httptest.NewRequest(tt.method, "/signup", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.SignUp(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestSignUpDuplicateUsername(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	body := `{"username":"alice","password":"secret"}`

	req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.SignUp(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("first signup status = %d, want %d", w.Code, http.StatusCreated)
	}

	req = httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()
	h.SignUp(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("duplicate signup status = %d, want %d", w.Code, http.StatusConflict)
	}
}

func TestSignIn(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	signup := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"username":"alice","password":"secret"}`))
	signup.Header.Set("Content-Type", "application/json")
	h.SignUp(httptest.NewRecorder(), signup)

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid credentials",
			body:       `{"username":"alice","password":"secret"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"message":"login successful"`,
		},
		{
			name:       "wrong password",
			body:       `{"username":"alice","password":"nope"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "unknown user",
			body:       `{"username":"bob","password":"secret"}`,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "empty body",
			body:       "",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/signin", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.SignIn(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

// stubStore wraps InMemStore and lets tests inject failures for specific methods.
type stubStore struct {
	*store.InMemStore
	createUserErr    error
	createCartErr    error
	createOrderErr   error
	createOrderCalls int
}

func (s *stubStore) CreateUser(ctx context.Context, username string, password string) (*models.User, error) {
	if s.createUserErr != nil {
		return nil, s.createUserErr
	}
	return s.InMemStore.CreateUser(ctx, username, password)
}

func (s *stubStore) CreateUserCart(ctx context.Context, cart *models.Cart) error {
	if s.createCartErr != nil {
		return s.createCartErr
	}
	return s.InMemStore.CreateUserCart(ctx, cart)
}

func (s *stubStore) CreateOrder(ctx context.Context, userID int, items []models.LineItem, total int, status string) (*models.Order, error) {
	s.createOrderCalls++
	if s.createOrderErr != nil {
		return nil, s.createOrderErr
	}
	return s.InMemStore.CreateOrder(ctx, userID, items, total, status)
}

func createCartForTest(t *testing.T, h *Handler, body string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	h.CreateUserCartAndAddItems(w, req)
	if w.Code != http.StatusCreated {
		t.Fatalf("create cart status = %d, want %d; body: %s", w.Code, http.StatusCreated, w.Body.String())
	}
}

func checkoutForTest(t *testing.T, h *Handler, userID int, key string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/user/orders", strings.NewReader(fmt.Sprintf(`{"user_id":%d}`, userID)))
	req.Header.Set("Idempotency-Key", key)
	w := httptest.NewRecorder()
	h.CreateOrderFromCart(w, req)
	return w
}

func cartExistsForTest(t *testing.T, h *Handler, userID int) bool {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/user/cart", nil)
	req.Header.Set("X-User-ID", strconv.Itoa(userID))
	w := httptest.NewRecorder()
	h.GetUserCart(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("get cart status = %d; body: %s", w.Code, w.Body.String())
	}
	return strings.Contains(w.Body.String(), `"id":"cart_`)
}

func TestCreateUserCartInvalidQuantity(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	for _, body := range []string{
		`{"user_id":1,"items":[{"item_id":1,"quantity":0}]}`,
		`{"user_id":1,"items":[{"item_id":1,"quantity":-2}]}`,
	} {
		req := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(body))
		w := httptest.NewRecorder()
		h.CreateUserCartAndAddItems(w, req)
		if w.Code != http.StatusBadRequest {
			t.Errorf("quantity %s: status = %d, want %d; body: %s", body, w.Code, http.StatusBadRequest, w.Body.String())
		}
	}
}

func TestCreateUserCartDuplicate(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	req := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(`{"user_id":1,"items":[{"item_id":2,"quantity":1}]}`))
	w := httptest.NewRecorder()
	h.CreateUserCartAndAddItems(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestCreateUserCartStoreConflict(t *testing.T) {
	s := &stubStore{InMemStore: store.NewInMemStore(), createCartErr: store.ErrCartExists}
	h := NewHandler(s)

	req := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(`{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`))
	w := httptest.NewRecorder()
	h.CreateUserCartAndAddItems(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}

func TestUpdateCartItemInvalidQuantity(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	req := httptest.NewRequest(http.MethodPatch, "/user/cart/items/1", strings.NewReader(`{"user_id":1,"quantity":0}`))
	w := httptest.NewRecorder()
	h.UpdateCartItem(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestUpdateCartItemNotFound(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	req := httptest.NewRequest(http.MethodPatch, "/user/cart/items/999", strings.NewReader(`{"user_id":1,"quantity":2}`))
	w := httptest.NewRecorder()
	h.UpdateCartItem(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestRemoveCartItemNotFound(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	req := httptest.NewRequest(http.MethodDelete, "/user/cart/items/999", strings.NewReader(`{"user_id":1}`))
	w := httptest.NewRecorder()
	h.RemoveCartItem(w, req)
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestCreateOrderFromCartNoCart(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)

	w := checkoutForTest(t, h, 1, "key-1")
	if w.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusNotFound, w.Body.String())
	}
}

func TestCreateOrderFromCartFailedPaymentKeepsCart(t *testing.T) {
	s := store.NewInMemStore()
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":10}]}`)

	w := checkoutForTest(t, h, 1, "key-2")
	if w.Code != http.StatusPaymentRequired {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusPaymentRequired, w.Body.String())
	}

	if !cartExistsForTest(t, h, 1) {
		t.Fatal("cart was deleted after a failed payment")
	}
}

func TestCreateOrderFromCartOrderErrorKeepsCart(t *testing.T) {
	s := &stubStore{InMemStore: store.NewInMemStore(), createOrderErr: errors.New("db down")}
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	w := checkoutForTest(t, h, 1, "key-3")
	if w.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusInternalServerError, w.Body.String())
	}

	if !cartExistsForTest(t, h, 1) {
		t.Fatal("cart was deleted even though order creation failed")
	}
}

func TestCreateOrderFromCartInsufficientStock(t *testing.T) {
	s := &stubStore{InMemStore: store.NewInMemStore(), createOrderErr: store.ErrInsufficientStock}
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	w := checkoutForTest(t, h, 1, "key-4")
	if w.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusBadRequest, w.Body.String())
	}
}

func TestCreateOrderFromCartIdempotency(t *testing.T) {
	s := &stubStore{InMemStore: store.NewInMemStore()}
	h := NewHandler(s)
	createCartForTest(t, h, `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`)

	first := checkoutForTest(t, h, 1, "key-5")
	if first.Code != http.StatusCreated {
		t.Fatalf("first checkout status = %d, want %d; body: %s", first.Code, http.StatusCreated, first.Body.String())
	}

	second := checkoutForTest(t, h, 1, "key-5")
	if second.Code != http.StatusCreated {
		t.Fatalf("replayed checkout status = %d, want %d; body: %s", second.Code, http.StatusCreated, second.Body.String())
	}
	if second.Body.String() != first.Body.String() {
		t.Errorf("replayed response differs: %s vs %s", second.Body.String(), first.Body.String())
	}
	if s.createOrderCalls != 1 {
		t.Errorf("CreateOrder calls = %d, want 1", s.createOrderCalls)
	}
}

func TestSignUpStoreConflict(t *testing.T) {
	s := &stubStore{InMemStore: store.NewInMemStore(), createUserErr: store.ErrUsernameTaken}
	h := NewHandler(s)

	req := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"username":"alice","password":"secret"}`))
	w := httptest.NewRecorder()
	h.SignUp(w, req)
	if w.Code != http.StatusConflict {
		t.Errorf("status = %d, want %d; body: %s", w.Code, http.StatusConflict, w.Body.String())
	}
}
