package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgres://postgres:2005@localhost:5432/xsolla_checkout_db")
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	postgresStore := store.NewPostgresStore(conn)
	handler := handlers.NewHandler(postgresStore)

	//itemStore := store.NewStore()
	//handler := handlers.NewHandler(itemStore)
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
	http.HandleFunc("/signup", handler.Signup)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.HandleFunc("/user/orders", handler.CreateOrder)
	http.HandleFunc("/users/{id}/orders", handler.GetOrdersByUserId)
	//http.HandleFunc("/signup",)
	//TODO: created-time for orders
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
