package test

import (
	"checkout-api/internal/storage/memory"
	"checkout-api/internal/transport/http/handler"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newOrderTest() (*memory.Store, *http.ServeMux) {
	s := memory.New()
	
	s.CreateItem("Wireless Mouse", "electronics", 19.99, 100)
	s.CreateItem("Mechanical Keyboard", "electronics", 79.99, 50)
	s.CreateItem("USB-C Cable", "electronics", 9.99, 200)
	
	h := handler.NewOrderHandler(s)
	
	mux := http.NewServeMux()
	mux.HandleFunc("POST /user/orders", h.Create)
	mux.HandleFunc("GET /orders/{id}", h.Get)
	mux.HandleFunc("GET /users/{id}/orders", h.GetOrderHistoryByUserID)
	mux.HandleFunc("DELETE /orders/{id}", h.CancelOrder)
	
	return s, mux
}

func TestCreateOrder(t *testing.T) {
	s, mux := newOrderTest()
	
	_, err := s.AddCartItem(1, "item-1", 2)
	if err != nil {
		t.Fatal(err)
	}
	
	req := httptest.NewRequest(
		http.MethodPost,
		"/user/orders",
		strings.NewReader(`{"user_id":1}`),
	)
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key-1")
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d want %d body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
	
	if !strings.Contains(w.Body.String(), `"status":"paid"`) {
		t.Fatal("expected paid order")
	}
}

func TestCreateOrderEmptyCart(t *testing.T) {
	_, mux := newOrderTest()
	
	req := httptest.NewRequest(
		http.MethodPost,
		"/user/orders",
		strings.NewReader(`{"user_id":1}`),
	)
	
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "key-2")
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Fatalf("got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestCreateOrderWithoutIdempotencyKey(t *testing.T) {
	s, mux := newOrderTest()
	
	_, _ = s.AddCartItem(1, "item-1", 1)
	
	req := httptest.NewRequest(
		http.MethodPost,
		"/user/orders",
		strings.NewReader(`{"user_id":1}`),
	)
	
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusBadRequest {
		t.Fatalf("got %d want %d", w.Code, http.StatusBadRequest)
	}
}

func TestGetOrder(t *testing.T) {
	s, mux := newOrderTest()
	
	_, _ = s.AddCartItem(1, "item-1", 1)
	
	order, err := s.CheckoutCart(1, "key-3", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	req := httptest.NewRequest(
		http.MethodGet,
		"/orders/"+order.ID,
		nil,
	)
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d", w.Code, http.StatusOK)
	}
	
	if !strings.Contains(w.Body.String(), order.ID) {
		t.Fatal("wrong order returned")
	}
}

func TestGetOrderNotFound(t *testing.T) {
	_, mux := newOrderTest()
	
	req := httptest.NewRequest(
		http.MethodGet,
		"/orders/order-999",
		nil,
	)
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusNotFound {
		t.Fatalf("got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestListOrdersForUser(t *testing.T) {
	s, mux := newOrderTest()
	
	_, _ = s.AddCartItem(1, "item-1", 1)
	
	_, err := s.CheckoutCart(1, "key-4", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	req := httptest.NewRequest(
		http.MethodGet,
		"/users/1/orders",
		nil,
	)
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d", w.Code, http.StatusOK)
	}
	
	if !strings.Contains(w.Body.String(), `"user_id":1`) {
		t.Fatal("expected user's orders")
	}
}

func TestCancelOrder(t *testing.T) {
	s, mux := newOrderTest()
	
	_, _ = s.AddCartItem(1, "item-1", 1)
	
	order, err := s.CheckoutCart(1, "key-5", nil)
	if err != nil {
		t.Fatal(err)
	}
	
	req := httptest.NewRequest(
		http.MethodDelete,
		"/orders/"+order.ID,
		nil,
	)
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d", w.Code, http.StatusOK)
	}
	
	if !strings.Contains(w.Body.String(), `"status":"cancelled"`) {
		t.Fatal("expected cancelled order")
	}
}

func TestCancelOrderNotFound(t *testing.T) {
	_, mux := newOrderTest()
	
	req := httptest.NewRequest(
		http.MethodDelete,
		"/orders/order-999",
		nil,
	)
	
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusNotFound {
		t.Fatalf("got %d want %d", w.Code, http.StatusNotFound)
	}
}