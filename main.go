package main

import (
	"log"
	"net/http"

	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore) // inject store to the handler constructor

	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemByID) //? slash at the end if dynamic

	http.HandleFunc("/user/orders", handler.CreateOrder)
	// http.HandleFunc("GET /users/{id}/orders", handler.GetOrdersByUserID) //! go 1.22+
	http.HandleFunc("/users/", handler.GetOrdersByUserID) // /users/{id}/orders

	//? convention for multiple methods on the same route
	http.HandleFunc("/user/cart", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case "GET":
			handler.GetUserCart(writer, request)
		case "POST":
			handler.CreateUserCartAndAddItems(writer, request)
		default:
			http.Error(writer, http.StatusText(http.StatusMethodNotAllowed),
				http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/user/cart/items/", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case "PATCH":
			handler.UpdateUserCartItemsQuantity(writer, request)
		case "DELETE":
			handler.DeleteUserCartItem(writer, request)
		default:
			http.Error(writer, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	})

	// DefaultServeMux is the default http where you handle routes and etc
	log.Fatal(http.ListenAndServe(":8080", middleware.CORS(http.DefaultServeMux)))
}
