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

	mux := http.NewServeMux()

	mux.HandleFunc("/items", handler.GetItems)
	mux.HandleFunc("/items/{id}", handler.GetItemByID)
	mux.HandleFunc("/orders", handler.CreateOrder)
	mux.HandleFunc("/orders/", handler.GetOrderByID)
	mux.HandleFunc("/users/{id}/orders", handler.GetUserOrders)
	mux.HandleFunc("/orders/{id}", handler.CancelOrder)
	mux.HandleFunc("/items/{id}", handler.UpdateStock)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
