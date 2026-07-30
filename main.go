package main

import (
	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"
	"log"
	"net/http"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemByID)      //? slash at the end if dynamic
	http.HandleFunc("/user/orders", handler.CreateOrder) // todo: update the handler
	// http.HandleFunc("GET /users/{id}/orders", handler.GetOrdersByUserID) //! go 1.22+
	http.HandleFunc("/users/", handler.GetOrdersByUserID) // /users/{id}/orders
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
