package main

import (
	"log"
	"net/http"
	"time"

	"checkout-api/handlers"
	"checkout-api/store"
)

func main() {
	s := store.NewStore()
	s.StartCleanupCart(5*time.Second, 30*time.Minute)
	idempotencyKeyStore := store.NewIdempotencyKeyStore()
	idempotencyKeyStore.StartCleanup(10*time.Second, 3*time.Second)
	h := handlers.NewHandler(s, idempotencyKeyStore)

	http.HandleFunc("/user/cart",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				h.GetUserCart(w, r)
			case http.MethodPost:
				h.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	http.HandleFunc("/items", h.GetItems)
	http.HandleFunc("/items/", h.GetItemByID)
	http.HandleFunc("/orders", h.CreateOrder)

	http.HandleFunc("/user/cart/items/",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				h.UpdateQuantity(w, r)
			case http.MethodDelete:
				h.DeleteItem(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	http.HandleFunc("/user/orders", h.MakePayment)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
