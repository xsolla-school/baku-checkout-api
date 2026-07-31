package handlers
//
//import (
//	"net/http"
//	"net/http/httptest"
//	"strings"
//	"testing"
//
//	"checkout-api/store"
//)
//
//func newTestHandler() *Handler {
//	s := store.NewStore()
//	return NewHandler(s, s, s)
//}
//
//func TestGetItems(t *testing.T) {
//	h := newTestHandler()
//
//	tests := []struct {
//		name   string
//		method string
//		status int
//		body   string
//	}{
//		{
//			name:   "get items",
//			method: http.MethodGet,
//			status: http.StatusOK,
//			body:   "Laptop",
//		},
//		{
//			name:   "method not allowed",
//			method: http.MethodPost,
//			status: http.StatusMethodNotAllowed,
//		},
//	}
//
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//
//			req := httptest.NewRequest(tt.method, "/items", nil)
//			w := httptest.NewRecorder()
//
//			h.GetItems(w, req)
//
//			if w.Code != tt.status {
//				t.Fatalf("got %d want %d", w.Code, tt.status)
//			}
//
//			if tt.body != "" && !strings.Contains(w.Body.String(), tt.body) {
//				t.Fatalf("expected body to contain %q", tt.body)
//			}
//		})
//	}
//}
//
//func TestGetItemByID(t *testing.T) {
//	h := newTestHandler()
//
//	tests := []struct {
//		name   string
//		path   string
//		status int
//		body   string
//	}{
//		{
//			name:   "existing item",
//			path:   "/items/1",
//			status: http.StatusOK,
//			body:   "Laptop",
//		},
//		{
//			name:   "missing item",
//			path:   "/items/999",
//			status: http.StatusNotFound,
//		},
//		{
//			name:   "invalid id",
//			path:   "/items/abc",
//			status: http.StatusBadRequest,
//		},
//	}
//}
//
//func TestCreateUserCartAndAddItems(t *testing.T) {
//
//	tests := []struct {
//		name   string
//		method string
//		body   string
//		status int
//	}{
//		{
//			name:   "valid request",
//			method: http.MethodPost,
//			body:   `{"user_id":1,"items":[{"item_id":1,"quantity":1}]}`,
//			status: http.StatusCreated,
//		},
//		{
//			name:   "invalid item",
//			method: http.MethodPost,
//			body:   `{"user_id":1,"items":[{"item_id":999,"quantity":1}]}`,
//			status: http.StatusNotFound,
//		},
//		{
//			name:   "empty cart",
//			method: http.MethodPost,
//			body:   `{"user_id":1,"items":[]}`,
//			status: http.StatusBadRequest,
//		},
//		{
//			name:   "bad json",
//			method: http.MethodPost,
//			body:   `{`,
//			status: http.StatusBadRequest,
//		},
//		{
//			name:   "wrong method",
//			method: http.MethodGet,
//			body:   "",
//			status: http.StatusMethodNotAllowed,
//		},
//	}
//
//	for _, tt := range tests {
//		t.Run(tt.name, func(t *testing.T) {
//
//			h := newTestHandler()
//
//			req := httptest.NewRequest(tt.method, "/orders", strings.NewReader(tt.body))
//			req.Header.Set("Content-Type", "application/json")
//
//			w := httptest.NewRecorder()
//
//			h.CreateOrder(w, req)
//
//			if w.Code != tt.status {
//				t.Fatalf("got %d want %d", w.Code, tt.status)
//			}
//		})
//	}
//}
