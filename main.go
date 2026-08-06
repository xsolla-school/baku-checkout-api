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
	cfg := LoadConfig()

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DBUrl)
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
	h := handlers.NewHandler(postgresStore, cfg.JWTSecret)

	// cart
	http.HandleFunc("GET /user/cart", handlers.AuthMiddleware(cfg.JWTSecret, h.GetUserCart))
	http.HandleFunc("PATCH /user/cart/items/{item_id}", handlers.AuthMiddleware(cfg.JWTSecret, h.UpsertCartItem))
	http.HandleFunc("DELETE /user/cart/items/{item_id}", handlers.AuthMiddleware(cfg.JWTSecret, h.RemoveCartItem))

	// orders
	http.HandleFunc("POST /orders", handlers.AuthMiddleware(cfg.JWTSecret, h.CreateOrder))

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
