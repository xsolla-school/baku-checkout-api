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
	http.HandleFunc("/item", handler.GetItemById)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users", handler.History)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
