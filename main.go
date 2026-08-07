package main

import (
	"checkout-api/auth"
	"checkout-api/handlers"
	"checkout-api/store"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		log.Fatalf("load .env: %v", err)
	}

	databaseURL, exists := os.LookupEnv("DATABASE_URL")
	if !exists || strings.TrimSpace(databaseURL) == "" {
		log.Fatal("DATABASE_URL environment variable is required")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, databaseURL)
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	fmt.Println("successfully connected to db")
	postgresStore := store.NewPostgresStore(conn)
	handler := handlers.NewHandler(postgresStore)

	userAuthStore := store.NewPostgresUserStore(conn)

	jwtSecret, exists := os.LookupEnv("JWT_SECRET")
	if !exists || strings.TrimSpace(jwtSecret) == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	tokenService, err := auth.NewTokenService(
		jwtSecret,
		15*time.Minute,
	)
	if err != nil {
		log.Fatalf("create token service: %v", err)
	}

	authHandler := handlers.NewAuthHandler(userAuthStore, tokenService)

	http.HandleFunc("/register", authHandler.CreateUser)
	http.HandleFunc("/login", authHandler.LoginUser)
	http.HandleFunc("/refresh", authHandler.RefreshToken)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItem)
	http.Handle("/item", tokenService.Middleware(http.HandlerFunc(handler.CreateOrder)))
	http.HandleFunc("/users/{id}/orders", handler.UserOrderHistory)
	http.HandleFunc("/user/orders", handler.SubmitOrder)
	http.HandleFunc("/cart/new", handler.CreateUserCart)
	http.Handle("/cart/user", tokenService.Middleware(http.HandlerFunc(handler.GetUserCart)))
	http.Handle("/user/cart/items/{id}", tokenService.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			handler.UpdateItemQuantity(w, r)
		case http.MethodDelete:
			handler.DeleteItemFromCart(w, r)
		default:
			http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		}
	}),
	),
	)

	log.Fatal(http.ListenAndServe(":8080", nil))
}
