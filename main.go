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
	http.HandleFunc("/user/cart",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				handler.GetUserCart(w, r)
			case http.MethodPost:
				handler.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.HandleFunc("/user/orders", handler.CreateOrder)
	http.HandleFunc("/users/{id}/orders", handler.GetOrdersByUserId)
	//TODO: created-time for orders
	//http.HandleFunc("/user/cart/items/{id}", handler.UpdateUserCartItemQuantity)
	//http.HandleFunc("/user/cart/items/{id}", handler.DeleteUserCartItem)
	http.HandleFunc("/user/cart/items/{id}",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				handler.UpdateUserCartItemQuantity(w, r)
			case http.MethodDelete:
				handler.DeleteUserCartItem(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
