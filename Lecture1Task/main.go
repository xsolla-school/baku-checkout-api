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

	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/{id}", handler.GetItemByID)

	http.HandleFunc("/orders", handler.CreateOrder)

	http.HandleFunc("/users/{id}/orders", handler.GetOrderByUserId)

	log.Fatal(http.ListenAndServe(":8081", nil))
}
