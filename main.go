package main

import (
	"checkout-api/auth"
	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("no .env file found, relying on real environment variables")
	}
	dbURL := os.Getenv("DB_URL")
	jwtSecret := os.Getenv("JWT_SECRET")
	if dbURL == "" || jwtSecret == "" {
		log.Fatal("DB_URL and JWT_SECRET must be set")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dbURL)
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")
	postgresStore := store.NewPostgresStore(conn)
	authManager := auth.NewManager(jwtSecret)
	redisCache := store.NewRedisCache("localhost:6379")
	handler := handlers.NewHandler(postgresStore, authManager, redisCache)
	requireAuth := middleware.JWTAuth(authManager)

	http.HandleFunc("/signup", handler.Signup)
	http.HandleFunc("/login", handler.Login)
	http.HandleFunc("/token", handler.RefreshToken)

	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)

	http.Handle("/users/cart", requireAuth(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				handler.GetUserCart(w, r)
			case http.MethodPost:
				handler.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})))

	http.Handle("/users/orders", requireAuth(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPost:
				handler.CreateOrder(w, r)
			case http.MethodGet:
				handler.GetOrdersByUserId(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})))
	//TODO: take id from the jwt token
	http.Handle("/users/cart/items/{id}", requireAuth(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				handler.UpdateUserCartItemQuantity(w, r)
			case http.MethodDelete:
				handler.DeleteUserCartItem(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})))

	log.Fatal(http.ListenAndServe(":8080", nil))
}
