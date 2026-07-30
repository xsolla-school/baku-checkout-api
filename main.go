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
	http.HandleFunc("/items/", handler.GetItem)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetOrdersByUser)
	http.HandleFunc("/user/cart",
		func(writer http.ResponseWriter, request *http.Request) {
			switch request.Method {
			case http.MethodGet:
				handler.GetUserCart(writer, request)
			case http.MethodPost:
				handler.CreateUserCart(writer, request)
			default:
				http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.HandleFunc("/user/cart/items/",
		func(writer http.ResponseWriter, request *http.Request) {
			switch request.Method {
			case http.MethodPatch:
				handler.UpdateCartItem(writer, request)
			case http.MethodDelete:
				handler.DeleteCartItem(writer, request)
			default:
				http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.HandleFunc("/user/orders", handler.CreateOrderFromCart)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
