package test

import (
	"checkout-api/internal/storage/memory"
	"checkout-api/internal/transport/http/handler"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func newCartTestMux() *http.ServeMux {
	s := memory.New()
	
	s.CreateItem("Wireless Mouse", "electronics", 19.99, 100)
	s.CreateItem("Mechanical Keyboard", "electronics", 79.99, 50)
	s.CreateItem("USB-C Cable", "electronics", 9.99, 200)
	
	h := handler.NewCartHandler(s)
	
	mux := http.NewServeMux()
	mux.HandleFunc("POST /user/cart/items", h.AddCartItem)
	mux.HandleFunc("GET /user/cart", h.GetCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.PatchItem)
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.DeleteItem)
	mux.HandleFunc("DELETE /user/cart", h.ClearCart)
	
	return mux
}

func TestAddCartItem(t *testing.T) {
	mux := newCartTestMux()
	
	body := `{
		"user_id":1,
		"item_id":"item-1",
		"quantity":2
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusCreated {
		t.Fatalf("got %d want %d body=%s", w.Code, http.StatusCreated, w.Body.String())
	}
	
	if !strings.Contains(w.Body.String(), "item-1") {
		t.Fatal("item not added to cart")
	}
}

func TestAddCartItemInvalidItem(t *testing.T) {
	mux := newCartTestMux()
	
	body := `{
		"user_id":1,
		"item_id":"item-999",
		"quantity":1
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusNotFound {
		t.Fatalf("got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestGetCart(t *testing.T) {
	mux := newCartTestMux()
	
	add := `{
		"user_id":1,
		"item_id":"item-1",
		"quantity":3
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(add))
	req.Header.Set("Content-Type", "application/json")
	
	mux.ServeHTTP(httptest.NewRecorder(), req)
	
	req = httptest.NewRequest(http.MethodGet, "/user/cart?user_id=1", nil)
	w := httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d", w.Code, http.StatusOK)
	}
	
	if !strings.Contains(w.Body.String(), "item-1") {
		t.Fatal("cart should contain item")
	}
}

func TestPatchCartItem(t *testing.T) {
	mux := newCartTestMux()
	
	add := `{
		"user_id":1,
		"item_id":"item-1",
		"quantity":1
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(add))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(httptest.NewRecorder(), req)
	
	patch := `{
		"user_id":1,
		"quantity":5
	}`
	
	req = httptest.NewRequest(http.MethodPatch, "/user/cart/items/item-1", strings.NewReader(patch))
	req.Header.Set("Content-Type", "application/json")
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d body=%s", w.Code, http.StatusOK, w.Body.String())
	}
	
	if !strings.Contains(w.Body.String(), `"quantity":5`) {
		t.Fatal("quantity not updated")
	}
}

func TestDeleteCartItem(t *testing.T) {
	mux := newCartTestMux()
	
	add := `{
		"user_id":1,
		"item_id":"item-1",
		"quantity":1
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(add))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(httptest.NewRecorder(), req)
	
	req = httptest.NewRequest(http.MethodDelete, "/user/cart/items/item-1?user_id=1", nil)
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("got %d want %d body=%s", w.Code, http.StatusOK, w.Body.String())
	}
}

func TestDeleteCartItemNotFound(t *testing.T) {
	mux := newCartTestMux()
	
	req := httptest.NewRequest(http.MethodDelete, "/user/cart/items/item-999?user_id=1", nil)
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusNotFound {
		t.Fatalf("got %d want %d", w.Code, http.StatusNotFound)
	}
}

func TestClearCart(t *testing.T) {
	mux := newCartTestMux()
	
	add := `{
		"user_id":1,
		"item_id":"item-1",
		"quantity":2
	}`
	
	req := httptest.NewRequest(http.MethodPost, "/user/cart/items", strings.NewReader(add))
	req.Header.Set("Content-Type", "application/json")
	mux.ServeHTTP(httptest.NewRecorder(), req)
	
	req = httptest.NewRequest(http.MethodDelete, "/user/cart?user_id=1", nil)
	
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusNoContent {
		t.Fatalf("got %d want %d", w.Code, http.StatusNoContent)
	}
	
	req = httptest.NewRequest(http.MethodGet, "/user/cart?user_id=1", nil)
	w = httptest.NewRecorder()
	
	mux.ServeHTTP(w, req)
	
	if w.Code != http.StatusOK {
		t.Fatalf("expected empty cart, got %d", w.Code)
	}
}