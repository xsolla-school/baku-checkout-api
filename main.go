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

	// Hands-on practice routes
	http.HandleFunc("/user/cart/items/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			handler.UpdateCartItem(w, r)
		case http.MethodDelete:
			handler.DeleteCartItem(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/user/orders", handler.CreateUserOrderFromCart)

	log.Println("Server running on :8080...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

//! EXERCISE 4: Implement caching for GetItems handler
//! EXERCISE 3 AND 1 : Create order and get item handlers were added
//! EXERCISE 2: Get user orders handler was added and you can see sceleton from the photo , our task is implement the exercises given on photo number 2, by orders without rush and understanding  
