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
	http.HandleFunc("/cart/new", handler.CreateUserCart)
	http.HandleFunc("/cart/user", handler.GetUserCart)

	http.HandleFunc("/user/cart/items/{id}", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			handler.UpdateItemQuantity(w, r)
		case http.MethodDelete:
			handler.DeleteItemFromCart(w, r)
		}
	})
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItem)
	http.HandleFunc("/item", handler.CreateOrder)
	http.HandleFunc("/users/{id}/orders", handler.UserOrderHistory)
	http.HandleFunc("/user/orders", handler.SubmitOrder)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
