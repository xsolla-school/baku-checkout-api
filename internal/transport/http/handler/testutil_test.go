package test

import (
	"checkout-api/internal/storage/memory"
	"checkout-api/internal/transport/http/handler"
	"net/http"
)

func newTestStore() *memory.Store {
	s := memory.New()
	
	s.CreateItem("Wireless Mouse", "electronics", 19.99, 100)
	s.CreateItem("Mechanical Keyboard", "electronics", 79.99, 50)
	s.CreateItem("USB-C Cable", "electronics", 9.99, 200)
	s.CreateItem("Notebook", "stationery", 2.50, 300)
	s.CreateItem("Ballpoint Pen", "stationery", 0.99, 500)
	
	return s
}

func newItemMux() *http.ServeMux {
	s := newTestStore()
	h := handler.NewItemHandler(s)
	
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items", h.FilterItemsByCategoryAndSortBy)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)
	mux.HandleFunc("POST /items", h.CreateItem)
	mux.HandleFunc("PUT /items/{id}", h.Replace)
	mux.HandleFunc("PATCH /items/{id}", h.PatchItem)
	mux.HandleFunc("DELETE /items/{id}", h.Delete)
	
	return mux
}