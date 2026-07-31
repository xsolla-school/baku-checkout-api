package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"checkout-api/models"
	"checkout-api/store"
)

// These tests are pre-written for you. After implementing the handlers,
// run them with: go test -v ./handlers/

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

func TestGetUserOrders(t *testing.T) {
	s := store.NewStore()
	h := NewHandler(s)

	s.CreateOrder(7, []models.LineItem{{ItemID: 1, Quantity: 1, Price: 120000}}, 120000, "pending")

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "valid user orders",
			method:     http.MethodGet,
			path:       "/users/7/orders",
			wantStatus: http.StatusOK,
			wantBody:   "\"id\":1",
		},
		{
			name:       "invalid user id",
			method:     http.MethodGet,
			path:       "/users/abc/orders",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "wrong method",
			method:     http.MethodPost,
			path:       "/users/7/orders",
			wantStatus: http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(tt.method, tt.path, nil)
			w := httptest.NewRecorder()

			h.GetUserOrders(w, req)

			if w.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if tt.wantBody != "" && !strings.Contains(w.Body.String(), tt.wantBody) {
				t.Errorf("body missing %q, got: %s", tt.wantBody, w.Body.String())
			}
		})
	}
}

func TestGetItemsSupportsCategoryFilteringAndPriceSort(t *testing.T) {
	s := store.NewStore()
	h := NewHandler(s)

	req := httptest.NewRequest(http.MethodGet, "/items?category=ELECTRONICS&sort=price", nil)
	w := httptest.NewRecorder()

	h.GetItems(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusOK)
	}

	var items []models.Item
	if err := json.NewDecoder(w.Body).Decode(&items); err != nil {
		t.Fatalf("decode response body: %v", err)
	}

	if len(items) != 6 {
		t.Fatalf("got %d items, want 6", len(items))
	}

	if items[0].Name != "Mouse" {
		t.Fatalf("first item = %q, want %q", items[0].Name, "Mouse")
	}

	for _, item := range items {
		if strings.ToLower(item.Category) != "electronics" {
			t.Fatalf("item %q has category %q, want electronics", item.Name, item.Category)
		}
	}
}

func TestCreateOrderCreatesSingleOrder(t *testing.T) {
	oldPaymentProcessor := processMockPaymentFn
	processMockPaymentFn = func() (PaymentResult, error) {
		return PaymentResult{Success: true, TransactionID: "txn_test"}, nil
	}
	defer func() {
		processMockPaymentFn = oldPaymentProcessor
	}()

	s := store.NewStore()
	h := NewHandler(s)

	body := strings.NewReader(`{"user_id":7,"items":[{"item_id":1,"quantity":1}]}`)
	req := httptest.NewRequest(http.MethodPost, "/orders", body)
	w := httptest.NewRecorder()

	h.CreateOrder(w, req)

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d", w.Code, http.StatusCreated)
	}

	if s.NextOrderId != 2 {
		t.Fatalf("NextOrderId = %d, want 2", s.NextOrderId)
	}
}
