package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
)

func main() {

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgresql://postgres:postgres@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItem)
	http.HandleFunc("/item", handler.CreateOrder)
	http.HandleFunc("/users/{id}/orders", handler.UserOrderHistory)
	http.HandleFunc("/user/orders", handler.SubmitOrder)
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

	log.Fatal(http.ListenAndServe(":8080", nil))
}
