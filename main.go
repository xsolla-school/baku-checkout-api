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
	mux.HandleFunc("GET /items", handler.GetItems)
	mux.HandleFunc("GET /items/{id}", handler.GetItemByID)
	mux.HandleFunc("POST /order", handler.CreateOrder)
	mux.HandleFunc("GET /users/{id}/orders", handler.GetOrdersByUserId)
	mux.HandleFunc("POST /order/{id}/pay", handler.MakePayment)

	log.Fatal(http.ListenAndServe(":8080", mux))

}
