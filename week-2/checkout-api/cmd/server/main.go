package main

import (
	middleware "checkout-api/internal/jwt-validator"
	services2 "checkout-api/internal/services"
	"checkout-api/internal/storage"
	transport "checkout-api/internal/transport"
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if it exists, but don't fail if it's missing (env vars might be set elsewhere)
	_ = godotenv.Load("../../.env")

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		log.Fatal("DB_URL environment variable is required")
	}

	jwtSecret := []byte(os.Getenv("JWT_SECRET"))
	if len(jwtSecret) == 0 {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	ctx := context.Background()

	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	postgresStore := storage.NewPostgresStore(conn)

	itemService := services2.NewItemService(postgresStore)
	cartService := services2.NewCartService(postgresStore)
	orderService := services2.NewOrderService(postgresStore)
	userService := services2.NewUserService(postgresStore, jwtSecret)

	itemHandler := transport.NewItemHandler(itemService)
	cartHandler := transport.NewCartHandler(cartService)
	orderHandler := transport.NewOrderHandler(orderService, cartService)
	userHandler := transport.NewUserHandler(userService)

	// Public routes
	http.HandleFunc("/signup", userHandler.SignUp)
	http.HandleFunc("/login", userHandler.Login)

	// Protected routes
	authMiddleware := middleware.JWTAuth(jwtSecret)

	http.Handle("/user/cart", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			cartHandler.GetUserCart(w, r)
		case http.MethodPost:
			cartHandler.AddCartItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	http.Handle("/user/cart/items/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			cartHandler.UpdateCartItem(w, r)
		case http.MethodDelete:
			cartHandler.RemoveCartItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	http.Handle("/user/orders", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			orderHandler.GetOrdersByUserID(w, r)
		case http.MethodPost:
			orderHandler.CreateOrderFromCart(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	// Items routes (some could be protected, but for now keeping them as they were)
	http.HandleFunc("/items", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			itemHandler.GetItems(w, r)
		case http.MethodPost:
			itemHandler.CreateItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/items/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			itemHandler.GetItemByID(w, r)
		case http.MethodPut:
			itemHandler.UpdateItem(w, r)
		case http.MethodDelete:
			itemHandler.DeleteItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// User management routes (protected)
	http.Handle("/users", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.ListUsers(w, r)
		case http.MethodPost:
			userHandler.CreateUser(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	http.Handle("/users/", authMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			userHandler.GetUser(w, r)
		case http.MethodPut:
			userHandler.UpdateUser(w, r)
		case http.MethodDelete:
			userHandler.DeleteUser(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))

	http.HandleFunc("/orders/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			orderHandler.GetOrderByID(w, r)
		} else if r.Method == http.MethodPatch && strings.HasSuffix(r.URL.Path, "/status") {
			orderHandler.UpdateOrderStatus(w, r)
		} else {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
