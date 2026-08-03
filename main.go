package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
	"strings"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	http.HandleFunc("/items", handler.GetItems)

	// /items/{id} — GET a single item
	http.HandleFunc("/items/", handler.GetItemById)

	// POST /orders — create a new order
	http.HandleFunc("/orders", handler.CreateOrder)

	
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/orders") || strings.HasSuffix(r.URL.Path, "/orders/") {
			handler.GetOrderHistory(w, r)
		} else {
			handler.GetOrderById(w, r)
		}
	})

	
	http.HandleFunc("/user/cart/items/", handler.CartItemHandler)

	http.HandleFunc("/user/orders", handler.PlaceOrder)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
