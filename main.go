package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
	"time"
)

func main() {
	itemStore := store.NewStore()

	cacheTTL := 60 * time.Second
	cachedHandler := handlers.NewHandlerWithCache(itemStore, cacheTTL)

	handler := handlers.NewHandler(itemStore)

	http.HandleFunc("/items", cachedHandler.GetItems)  
	http.HandleFunc("/items/", handler.GetItemByID)     
	http.HandleFunc("/orders", handler.CreateOrder)     
	http.HandleFunc("/users/", handler.GetUserOrders) 

	log.Println("Server running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

//! EXERCISE 4: Implement caching for GetItems handler
//! EXERCISE 3 AND 1 : Create order and get item handlers were added
//! EXERCISE 2: Get user orders handler was added