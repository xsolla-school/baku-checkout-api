package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"time"

	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}

	ctx := context.Background()
	jwtSecret := os.Getenv("JWT_SECRET")
	databaseURL := os.Getenv("DATABASE_URL")

	refreshDaysStr := os.Getenv("REFRESH_TOKEN_EXPIRE_DAY")
	refreshDays, err := strconv.Atoi(refreshDaysStr)
	if err != nil {
		panic("REFRESH_TOKEN_EXPIRE_DAY is missing or not a valid number")
	}
	refreshTokenExpiry := time.Duration(refreshDays) * 24 * time.Hour

	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to postgres")

	// s := store.NewInMemStore()
	postgresStore := store.NewPostgresStore(conn)
	h := handlers.NewHandler(postgresStore, jwtSecret, refreshTokenExpiry)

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
	http.HandleFunc("POST /token", h.IssueJWT)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
