package main

import (
	"log"
	"net/http"

	"checkout-api/handlers"
	"checkout-api/store"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)

	http.HandleFunc("/user/cart",
		func(writer http.ResponseWriter, request *http.Request) {
			switch request.Method {
			case http.MethodGet:
				handler.GetUserCart(writer, request)
			case http.MethodPost:
				handler.CreateUserCartAndAddItems(writer, request)
			default:
				http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.HandleFunc("/user/cart/items/", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPatch:
			handler.UpdateUserCartQuantity(writer, request)
		case http.MethodDelete:
			handler.DeleteUserCartItem(writer, request)
		default:
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/user/orders", handler.PlaceOrder)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemByID)
	http.HandleFunc("/users/", handler.GetOrdersByUserID)
	http.HandleFunc("/orders", handler.CreateOrder)
	log.Fatal(http.ListenAndServe(":8080", nil))
}
