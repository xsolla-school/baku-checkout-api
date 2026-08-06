package handlers

import (
	"checkout-api/internal/models"
	"checkout-api/internal/store"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGetItems(t *testing.T) {
	s := store.NewStore()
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
	s := store.NewStore()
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
			mux := http.NewServeMux()
			mux.HandleFunc("/items/{id}", h.GetItemByID)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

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
		path       string
		cartItemID int
		noCart     bool
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid order",
			method:     http.MethodPost,
			path:       "/user/orders",
			cartItemID: 1,
			wantStatus: http.StatusCreated,
			wantBody:   `"status":"paid"`,
		},
		{
			name:       "invalid item",
			method:     http.MethodPost,
			path:       "/user/orders",
			cartItemID: 999,
			wantStatus: http.StatusBadRequest,
			wantBody:   "not found",
		},
		{
			name:       "cart is empty",
			method:     http.MethodPost,
			path:       "/user/orders",
			noCart:     true,
			wantStatus: http.StatusBadRequest,
			wantBody:   "empty",
		},
		{
			name:       "wrong method",
			method:     http.MethodGet,
			path:       "/user/orders",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := store.NewStore()

			if !tt.noCart && tt.cartItemID != 0 {
				s.Carts[1] = &models.Cart{
					UserID: 1,
					CartItems: []models.CartItem{
						{ItemID: tt.cartItemID, Quantity: 1},
					},
					LastActivityAt: time.Now(),
				}
			}

			h := NewHandler(s)

			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(""))
			req.Header.Set("X-User-Id", "1")
			req.Header.Set("Idempotency-Key", "test-key-"+tt.name)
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

func TestGetUserOrders(t *testing.T) {
	s := store.NewStore()
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid user",
			method:     http.MethodGet,
			path:       "/users/1/orders",
			wantStatus: http.StatusOK,
			wantBody:   `[{"id":1,"user_id":1,"line_items":[{"item_id":1,"quantity":1,"price":120000},{"item_id":2,"quantity":2,"price":2500}],"total_price":125000,"status":"paid"},{"id":2,"user_id":1,"line_items":[{"item_id":3,"quantity":3,"price":8000}],"total_price":24000,"status":"pending"}]`,
		},
		{
			name:       "invalid ID",
			method:     http.MethodGet,
			path:       "/users/abc/orders",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			path:       "/users/1/orders",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			mux := http.NewServeMux()
			mux.HandleFunc("/users/{id}/orders", h.GetUserOrders)

			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())

			}
		})
	}
}

func TestGetOrderByID(t *testing.T) {

	s := store.NewStore()
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid order",
			method:     http.MethodGet,
			path:       "/orders/1",
			wantStatus: http.StatusOK,
			wantBody:   `{"id":1,"user_id":1,"line_items":[{"item_id":1,"quantity":1,"price":120000},{"item_id":2,"quantity":2,"price":2500}],"total_price":125000,"status":"paid"}`,
		},
		{
			name:       "invalid ID",
			method:     http.MethodGet,
			path:       "/orders/abc",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			path:       "/orders/1",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()
			h.GetOrderByID(w, req)
			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestUpdateStock(t *testing.T) {
	s := store.NewStore()
	h := NewHandler(s)

	tests := []struct {
		name       string
		method     string
		body       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid stock",
			method:     http.MethodPatch,
			body:       `{"id":1, "stock":120000}`,
			path:       "/items/1",
			wantStatus: http.StatusOK,
		},
		{
			name:       "invalid ID",
			method:     http.MethodPatch,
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
			mux := http.NewServeMux()

			mux.HandleFunc("/items/{id}", h.UpdateStock)

			req := httptest.NewRequest(tt.method, tt.path, strings.NewReader(tt.body))
			w := httptest.NewRecorder()

			mux.ServeHTTP(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)

			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())

			}

		})
	}
}
