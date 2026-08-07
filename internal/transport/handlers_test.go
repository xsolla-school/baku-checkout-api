package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"checkout-api/internal/services"
	store "checkout-api/internal/storage"
)

const testJWTSigningSecret = "test-jwt-signing-secret"

func newTestHandler() *Handler {
	s := store.NewInMemStore()

	return NewHandler(HandlerDeps{
		ItemService:      services.NewItemService(s),
		CartService:      services.NewCartService(s),
		OrderService:     services.NewOrderService(s),
		UserService:      services.NewUserService(s),
		AuthService:      services.NewAuthService(s, testJWTSigningSecret),
		JWTSigningSecret: testJWTSigningSecret,
	})
}

func loginAndGetToken(t *testing.T, h *Handler, email string, password string) string {
	t.Helper()

	loginReq := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"`+email+`","password":"`+password+`"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()

	h.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d, body=%s", loginW.Code, http.StatusOK, loginW.Body.String())
	}

	var response LoginResponse
	if err := json.Unmarshal(loginW.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}

	return response.Token
}

func loginAndGetTokens(t *testing.T, h *Handler, email string, password string) LoginResponse {
	t.Helper()

	loginReq := httptest.NewRequest(http.MethodPost, "/login", strings.NewReader(`{"email":"`+email+`","password":"`+password+`"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginW := httptest.NewRecorder()

	h.Login(loginW, loginReq)

	if loginW.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d, body=%s", loginW.Code, http.StatusOK, loginW.Body.String())
	}

	var response LoginResponse
	if err := json.Unmarshal(loginW.Body.Bytes(), &response); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}

	return response
}

func withAuth(t *testing.T, h *Handler, token string, handlerFunc http.HandlerFunc) http.Handler {
	t.Helper()

	return h.AuthMiddleware(http.HandlerFunc(handlerFunc))
}

func TestGetItems(t *testing.T) {
	h := newTestHandler()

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
	h := newTestHandler()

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
			if strings.HasPrefix(tt.path, "/items/") {
				req.SetPathValue("item_id", strings.TrimPrefix(tt.path, "/items/"))
			}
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
			name:       "missing authorization header",
			method:     http.MethodGet,
			userID:     "",
			setupCart:  false,
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "invalid authorization header",
			method:     http.MethodGet,
			userID:     "invalid",
			setupCart:  false,
			wantStatus: http.StatusUnauthorized,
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
			h := newTestHandler()

			token := ""
			if tt.userID != "" && tt.userID != "invalid" {
				signUpReq := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"user`+tt.userID+`@example.com","password":"secret123456"}`))
				signUpReq.Header.Set("Content-Type", "application/json")
				signUpW := httptest.NewRecorder()
				h.SignUp(signUpW, signUpReq)

				token = loginAndGetToken(t, h, "user"+tt.userID+"@example.com", "secret123456")
			}

			if tt.setupCart {
				createReq := httptest.NewRequest(http.MethodPost, "/user/cart", strings.NewReader(`{"items":[{"item_id":1,"quantity":2}]}`))
				createReq.Header.Set("Content-Type", "application/json")
				if token != "" {
					createReq.Header.Set("Authorization", "Bearer "+token)
				}
				createW := httptest.NewRecorder()
				withAuth(t, h, token, h.CreateUserCartAndAddItems).ServeHTTP(createW, createReq)
			}

			req := httptest.NewRequest(tt.method, "/user/cart", nil)
			if token != "" {
				req.Header.Set("Authorization", "Bearer "+token)
			}
			if tt.userID == "invalid" {
				req.Header.Set("Authorization", "Bearer invalid-token")
			}
			w := httptest.NewRecorder()

			withAuth(t, h, token, h.GetUserCart).ServeHTTP(w, req)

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
			body:       `{"items":[{"item_id":1,"quantity":1}]}`,
			wantStatus: http.StatusCreated,
			wantBody:   `"status":"paid"`,
		},
		{
			name:       "invalid item",
			method:     http.MethodPost,
			body:       `{"items":[{"item_id":999,"quantity":1}]}`,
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
			h := newTestHandler()

			signUpReq := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"safiyar@example.com","password":"secret123456"}`))
			signUpReq.Header.Set("Content-Type", "application/json")
			signUpW := httptest.NewRecorder()
			h.SignUp(signUpW, signUpReq)

			token := loginAndGetToken(t, h, "safiyar@example.com", "secret123456")

			req := httptest.NewRequest(tt.method, "/orders", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			w := httptest.NewRecorder()

			withAuth(t, h, token, h.CreateOrder).ServeHTTP(w, req)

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
			name:       "valid signup",
			method:     http.MethodPost,
			body:       `{"email":"safiyar@example.com","password":"secret123456"}`,
			wantStatus: http.StatusCreated,
			wantBody:   `"email":"safiyar@example.com"`,
		},
		{
			name:       "duplicate email",
			method:     http.MethodPost,
			body:       `{"email":"safiyar@example.com","password":"secret123456"}`,
			wantStatus: http.StatusConflict,
			wantBody:   "email already exists",
		},
		{
			name:       "missing email",
			method:     http.MethodPost,
			body:       `{"email":"","password":"secret123456"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "email is required",
		},
		{
			name:       "invalid email",
			method:     http.MethodPost,
			body:       `{"email":"not-an-email","password":"secret123456"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "email is invalid",
		},
	}

	h := newTestHandler()

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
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

func TestLogin(t *testing.T) {
	h := newTestHandler()

	signUpReq := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"safiyar@example.com","password":"secret123456"}`))
	signUpReq.Header.Set("Content-Type", "application/json")
	signUpW := httptest.NewRecorder()
	h.SignUp(signUpW, signUpReq)

	tests := []struct {
		name       string
		method     string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid login",
			method:     http.MethodPost,
			body:       `{"email":"safiyar@example.com","password":"secret123456"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"refresh_token":"`,
		},
		{
			name:       "wrong password",
			method:     http.MethodPost,
			body:       `{"email":"safiyar@example.com","password":"wrong-password"}`,
			wantStatus: http.StatusUnauthorized,
			wantBody:   "invalid credentials",
		},
		{
			name:       "user not found",
			method:     http.MethodPost,
			body:       `{"email":"unknown@example.com","password":"secret123456"}`,
			wantStatus: http.StatusUnauthorized,
			wantBody:   "invalid credentials",
		},
		{
			name:       "invalid email format",
			method:     http.MethodPost,
			body:       `{"email":"invalid-email","password":"secret123456"}`,
			wantStatus: http.StatusBadRequest,
			wantBody:   "email is invalid",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, "/login", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.Login(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestToken(t *testing.T) {
	h := newTestHandler()

	signUpReq := httptest.NewRequest(http.MethodPost, "/signup", strings.NewReader(`{"email":"safiyar@example.com","password":"secret123456"}`))
	signUpReq.Header.Set("Content-Type", "application/json")
	signUpW := httptest.NewRecorder()
	h.SignUp(signUpW, signUpReq)

	loginResponse := loginAndGetTokens(t, h, "safiyar@example.com", "secret123456")

	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid token rotation",
			body:       `{"refresh_token":"` + loginResponse.RefreshToken + `"}`,
			wantStatus: http.StatusOK,
			wantBody:   `"refresh_token":"`,
		},
		{
			name:       "invalid refresh token",
			body:       `{"refresh_token":"invalid-token"}`,
			wantStatus: http.StatusUnauthorized,
			wantBody:   "invalid refresh token",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/token", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			h.Token(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}
