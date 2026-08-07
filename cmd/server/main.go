package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"

	store "checkout-api/internal/storage"
	handlers "checkout-api/internal/transport"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL      string `env:"DATABASE_URL"`
	JWTSigningSecret string `env:"JWT_SIGNING_SECRET"`
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		panic(err)
	}

	cfg, err := loadConfig()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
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
	h := handlers.NewHandler(postgresStore, cfg.JWTSigningSecret)
	authMiddleware := h.AuthMiddleware

	http.HandleFunc("/user/cart/items/{item_id}",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				authMiddleware(http.HandlerFunc(h.UpdateCartItem)).ServeHTTP(w, r)
			case http.MethodDelete:
				authMiddleware(http.HandlerFunc(h.RemoveCartItem)).ServeHTTP(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.HandleFunc("/user/cart",
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				authMiddleware(http.HandlerFunc(h.GetUserCart)).ServeHTTP(w, r)
			case http.MethodPost:
				authMiddleware(http.HandlerFunc(h.CreateUserCartAndAddItems)).ServeHTTP(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.Handle("/user/orders", authMiddleware(http.HandlerFunc(h.CreateOrderFromCart)))
	http.HandleFunc("/signup", h.SignUp)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/token", h.Token)

	http.HandleFunc("/items", h.GetItems)
	http.HandleFunc("/items/{item_id}", h.GetItemByID)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func loadConfig() (*Config, error) {
	databaseURL, err := requireEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}

	jwtSigningSecret, err := requireEnv("JWT_SIGNING_SECRET")
	if err != nil {
		return nil, err
	}

	return &Config{
		DatabaseURL:      databaseURL,
		JWTSigningSecret: jwtSigningSecret,
	}, nil
}

func requireEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}

	return value, nil
}
