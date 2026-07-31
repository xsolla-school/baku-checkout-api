package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"github.com/go-chi/chi/v5"
	"log"
	"net/http"
)

func main() {
	itemStore := store.NewStore()
	r := chi.NewRouter()
	handler := handlers.NewHandler(itemStore)
	r.Get("/items", handler.GetItems)
	r.Get("/items/{id}", handler.GetItem)
	r.Post("/orders", handler.CreateOrder)
	r.Get("/user/{id}/orders", handler.GetOrdersByUserId)
	r.Get("/user/cart", handler.GetUserCart)
	r.Post("/user/cart", handler.CreateUserCartAndAddItems)
	r.Patch("/user/cart/items/{id}", handler.UpdateQuantityOfItem)
	r.Delete("/user/cart/items/{id}", handler.RemoveItem)
	r.Post("/user/orders", handler.PlaceOrder)

	log.Fatal(http.ListenAndServe(":8081", r))
}
