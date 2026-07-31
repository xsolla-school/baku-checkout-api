package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	mux := http.NewServeMux()

	mux.HandleFunc("/items", handler.GetItems)
	mux.HandleFunc("/items/", handler.GetItemById)

	mux.HandleFunc("/user/cart/items/", handler.CartItems)

	mux.HandleFunc("/orders", handler.CreateOrder)
	mux.HandleFunc("/user/orders", handler.PlaceUserOrder)
	mux.HandleFunc("/users/", handler.History)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(mux)))
}
