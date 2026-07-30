package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {

	newStore := store.NewStore()
	handler := handlers.NewHandler(newStore)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /items", handler.GetItems)
	mux.HandleFunc("GET /items/{id}", handler.GetItemByID)
	mux.HandleFunc("PATCH /items/{id}", handler.UpdateStock)

	mux.HandleFunc("POST /user/orders", handler.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", handler.GetOrderByID)
	mux.HandleFunc("GET /users/{id}/orders", handler.GetUserOrders)
	mux.HandleFunc("POST /orders/{id}", handler.CancelOrder)

	mux.HandleFunc("POST /user/cart", handler.CreateCart)
	mux.HandleFunc("GET /user/cart", handler.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", handler.UpdateCartItems)

	registerDocsRoutes(mux)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
