package main

import (
	"log"
	"net/http"

	"checkout-api/handlers"
	"checkout-api/service"
	"checkout-api/store"
)

func main() {
	s := store.NewStore()
	orderSvc := service.NewOrderService(s)
	cartSvc := service.NewCartService(s)
	h := handlers.NewHandler(s, orderSvc, cartSvc)

	http.HandleFunc("/user/cart", h.HandleCart) /// I can do without additional functions in go 1.22 like GET / POST / DELETE / PUT as prefix
	http.HandleFunc("/user/cart/items/", h.HandleCartItems)
	http.HandleFunc("/items", h.GetItems)
	http.HandleFunc("/items/", h.GetItemByID)
	http.HandleFunc("/orders", h.CreateOrder)
	http.HandleFunc("/users/", h.GetUserOrders) // GET /users/{id}/orders

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
