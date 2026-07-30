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
	http.HandleFunc("/items/", handler.GetItemByID)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetUserOrders)
	http.HandleFunc("/cart", handler.CreateUserCartandAddItems)
	http.HandleFunc("/cart/users/", handler.GetUserCart)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
