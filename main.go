package main

import (
	"checkout-api/nosql"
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
	nosql.RunRedisDemo()

	connStr := "postgresql://postgres:12345@localhost:5432/Checkout_Api"

	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatalf("PostgreSQL-ə qoşulmaq mümkün olmadı: %v\n", err)
	}
	defer conn.Close(ctx)

	if err = conn.Ping(ctx); err != nil {
		log.Fatalf("Postgres ping xətası: %v\n", err)
	}
	fmt.Println("PostgreSQL bazasına uğurla qoşuldu")

	postgresStore := store.NewPostgresStore(conn)
	h := handlers.NewHandler(postgresStore)

	mux := http.NewServeMux()

	// Items
	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)

	// Users
	mux.HandleFunc("GET /users", h.GetUsers)
	mux.HandleFunc("GET /users/{id}", h.GetUserByID)
	mux.HandleFunc("POST /signup", h.SignUp)

	// Orders
	mux.HandleFunc("GET /orders", h.GetOrders)
	mux.HandleFunc("GET /users/{id}/orders", h.GetOrdersByUserID)
	mux.HandleFunc("POST /user/orders", h.CreateOrderFromCart)

	// Cart
	mux.HandleFunc("POST /user/cart", h.CreateUserCartAndAddItems)
	mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateQuantity)
	mux.HandleFunc("DELETE /user/cart/items/{id}", h.DeleteItem)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
