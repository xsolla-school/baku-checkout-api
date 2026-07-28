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
	http.HandleFunc("GET /items", handler.GetItems)
	http.HandleFunc("GET /items/{id}", handler.GetItemById)
	http.HandleFunc("POST /orders", handler.CreateOrder)
	http.HandleFunc("GET /users/{id}/orders", handler.GetOrderHistory)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
