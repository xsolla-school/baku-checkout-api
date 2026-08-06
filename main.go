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
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: no .env file: %v", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	jwtSigningSecret := os.Getenv("JWT_SIGNING_SECRET")
	if jwtSigningSecret == "" {
		log.Fatal("JWT_SIGNING_SECRET is not set")
	}
	handlers.SigningSecret = jwtSigningSecret

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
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
	http.HandleFunc("GET /user/cart", h.RequireAuth(h.GetUserCart))
	http.HandleFunc("PATCH /user/cart/items/{item_id}", h.RequireAuth(h.UpsertCartItem))
	http.HandleFunc("DELETE /user/cart/items/{item_id}", h.RequireAuth(h.RemoveCartItem))

	// orders
	http.HandleFunc("POST /orders", h.RequireAuth(h.CreateOrder))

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
