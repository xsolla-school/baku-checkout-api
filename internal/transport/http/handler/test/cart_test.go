package test

import (
	"checkout-api/internal/transport/http/handler"
	"net/http"
)

func newCartMux() *http.ServeMux {
	s := handler.newTestStore()
	
	h := handler.NewCartHandler(s)
	
	mux := http.NewServeMux()
	
	mux.HandleFunc("POST /user/cart/items", h.AddCartItem)
	mux.HandleFunc("GET /user/cart", h.GetCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.PatchItem)
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.DeleteItem)
	
	return mux
}
