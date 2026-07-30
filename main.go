package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	// Subpath matching requires a trailing slash in Standard Go http.ServeMux
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.History)
	http.HandleFunc("/user/cart/items/", handler.CartItems)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
