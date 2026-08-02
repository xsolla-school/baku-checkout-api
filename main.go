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
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetUserOrders)
	// handles POST /cart and GET /cart
	http.HandleFunc("/cart", func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
		case http.MethodPost:
			handler.CreateUserCartandAddItems(responseWriter, httpRequest)
		case http.MethodGet:
			handler.GetUserCart(responseWriter, httpRequest)
		default:
			http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})
	http.HandleFunc("/cart/users/", handler.GetUserCart)

	// handles PATCH /user/cart/items/{id} and DELETE /user/cart/items/{id}
	http.HandleFunc("/user/cart/items/", func(responseWriter http.ResponseWriter, httpRequest *http.Request) {
		switch httpRequest.Method {
		case http.MethodPatch:
			handler.UpdateCartItemQuantity(responseWriter, httpRequest)
		case http.MethodDelete:
			handler.DeleteCartItem(responseWriter, httpRequest)
		default:
			http.Error(responseWriter, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/user/orders", handler.CreateUserOrder)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
