package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {
	mux := http.NewServeMux()

	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)
	mux.HandleFunc("/items", handler.GetItems)
	mux.HandleFunc("/items/", handler.GetItemByID)
	mux.HandleFunc("/order", handler.CreateOrder)
	mux.HandleFunc("GET /users/{id}/orders", handler.GetOrdersByUserId)

	log.Fatal(http.ListenAndServe(":8080", mux))

}
