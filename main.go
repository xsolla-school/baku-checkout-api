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
	http.HandleFunc("/user", handler.CreateUser)
	http.HandleFunc("/user/order", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetUserByID)
	http.HandleFunc("/users/{id}/orders", handler.GetOrdersByUserid)

	http.HandleFunc("/user/cart",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost:
				handler.CreateUserCartAndAddItems(w, r)
			case http.MethodGet:
				handler.GetUserCart(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})

	http.HandleFunc("/user/cart/items/",
		func(w http.ResponseWriter, r *http.Request) {

			switch r.Method {
			case http.MethodPatch:
				handler.UpdateCartItemQuantity(w, r)
			case http.MethodDelete:
				handler.DeleteCartItem(w, r)
			default:
				http.Error(w,
					"method not allowed",
					http.StatusMethodNotAllowed)
			}

		})

	log.Fatal(http.ListenAndServe(":8080", nil))
}
