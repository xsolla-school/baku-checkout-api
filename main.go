package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {
	st := store.NewStore()
	h := handlers.NewHandler(st)

	mux := http.NewServeMux()

	// Items
	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)

	// Users
	mux.HandleFunc("GET /users", h.GetUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUserByID)
	mux.HandleFunc("POST /users", h.CreateUser)

	// Orders
	mux.HandleFunc("GET /orders", h.GetOrders)
	mux.HandleFunc("GET /users/{id}/orders", h.GetOrdersByUserID)
	mux.HandleFunc("POST /user/orders", h.CreateOrder)

	// Cart
	mux.HandleFunc("POST /user/cart", h.CreateUserCartAndAddItems)
	mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateQuantity)
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.DeleteItem)

	log.Println("Server running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
