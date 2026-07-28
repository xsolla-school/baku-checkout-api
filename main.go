package main

import (
	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemByID) //? slash at the end if dynamic
	http.HandleFunc("/orders", handler.CreateOrder)
	// http.HandleFunc("GET /users/{id}/orders", handler.GetOrdersByUserID) //! go 1.22+
	http.HandleFunc("/users/", handler.GetOrdersByUserID) // /users/{id}/orders

	// DefaultServeMux is the default http where you handle routes and etc
	log.Fatal(http.ListenAndServe(":8080", middleware.CORS(http.DefaultServeMux)))
}
