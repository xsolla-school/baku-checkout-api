package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"checkout-api/payment"
	"log"
	"net/http"
)

func main() {
	itemStore := store.NewStore()
	paymentService := payment.NewMockPaymentService(50)
	handler := handlers.NewHandler(itemStore,paymentService)
	
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/{id}", handler.GetItem)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/{id}/orders", handler.GetOrderByUserID)
	
	log.Fatal(http.ListenAndServe(":8080", nil))
}
