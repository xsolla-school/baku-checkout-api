package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error when loading .env")
		return
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DB_CONNECTION_STRING"))
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	// s := store.NewInMemStore()
	postgresStore := store.NewPostgresStore(conn)
	h := handlers.NewHandler(postgresStore)

	// cart
	http.HandleFunc("GET /user/cart", handlers.JWTMiddleWare(h.GetUserCart))
	http.HandleFunc("PATCH /user/cart/items/{item_id}", handlers.JWTMiddleWare(h.UpsertCartItem))
	http.HandleFunc("DELETE /user/cart/items/{item_id}", handlers.JWTMiddleWare(h.RemoveCartItem))

	// orders
	http.HandleFunc("POST /orders", h.CreateOrder)

	// items
	http.HandleFunc("GET /items", h.GetItems)
	http.HandleFunc("GET /items/{item_id}", h.GetItemByID)

	// users
	http.HandleFunc("POST /signup", h.CreateUser)
	http.HandleFunc("POST /login", h.LoginUser)
	http.HandleFunc("POST /token", h.IssueJWT)

	fmt.Println("Server starting on :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
