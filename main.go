package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, os.Getenv("DB_CONN"))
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
	http.HandleFunc("GET /user/cart", h.JWTMiddleware(h.GetUserCart))
	http.HandleFunc("PATCH /user/cart/items/{item_id}", h.JWTMiddleware(h.UpsertCartItem))
	http.HandleFunc("DELETE /user/cart/items/{item_id}", h.JWTMiddleware(h.RemoveCartItem))

	// orders
	http.HandleFunc("POST /orders", h.JWTMiddleware(h.CreateOrder))

	// items
	http.HandleFunc("GET /items", h.GetItems)
	http.HandleFunc("GET /items/{item_id}", h.GetItemByID)

	// users
	http.HandleFunc("POST /signup", h.CreateUser)
	http.HandleFunc("POST /login", h.LoginUser)
	http.HandleFunc("GET /token", h.IssueJWT)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
