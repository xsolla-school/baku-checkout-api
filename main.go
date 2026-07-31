package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"log"
	"net/http"
	"strings"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	http.HandleFunc("/items", handler.GetItems)

	// /items/{id} — GET a single item
	http.HandleFunc("/items/", handler.GetItemById)

	// POST /orders — create a new order
	http.HandleFunc("/orders", handler.CreateOrder)

	// /users/{id} and /users/{id}/orders both live under the "/users/" prefix,
	// so dispatch between them here based on whether the path ends in "/orders".
	http.HandleFunc("/users/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/orders") || strings.HasSuffix(r.URL.Path, "/orders/") {
			handler.GetOrderHistory(w, r)
		} else {
			handler.GetOrderById(w, r)
		}
	})

	// --- Added for Tasks 1, 2, 3 ---
	// PATCH /user/cart/items/{id}  -> update quantity (Task 1)
	// DELETE /user/cart/items/{id} -> remove item (Task 2)
	// (single route, dispatched by method inside CartItemHandler since
	// net/http's classic mux only allows one handler per path pattern)
	http.HandleFunc("/user/cart/items/", handler.CartItemHandler)

	// POST /user/orders -> place order from cart, with idempotency (Task 3)
	http.HandleFunc("/user/orders", handler.PlaceOrder)

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
