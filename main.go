package main

import (
	"checkout-api/handlers"
	"checkout-api/service"
	"checkout-api/store"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DbURL         string
	JWTSecret     string
	RefreshSecret string
}

func loadConfig() (*Config, error) {

	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL environment variable not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable not set")
	}

	refreshSecret := os.Getenv("REFRESH_SECRET")
	if refreshSecret == "" {
		return nil, errors.New("REFRESH_SECRET environment variable not set")
	}

	cfg := &Config{
		Port:          port,
		DbURL:         dbURL,
		JWTSecret:     jwtSecret,
		RefreshSecret: refreshSecret,
	}

	return cfg, nil
}

func main() {

	fmt.Sprintln("Starting server on port 8080...")

	cfg, err := loadConfig()

	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DbURL)
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	postgresStore := store.NewPostgresStore(conn)
	svc := service.NewService(postgresStore)
	h := handlers.NewHandler(svc)

	//newStore := store.NewStore()
	//newStore.StartCartCleanupJob()

	//handler := handlers.NewHandler(newStore)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)
	mux.HandleFunc("PATCH /items/{id}", h.UpdateStock)

	mux.HandleFunc("POST /user/orders", h.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)
	mux.HandleFunc("GET /users/{id}/orders", h.GetUserOrders)
	mux.HandleFunc("POST /orders/{id}", h.CancelOrder)

	mux.HandleFunc("POST /user/cart", h.CreateCart)
	mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateCartItems)

	mux.HandleFunc("DELETE /user/cart", h.DeleteCart)

	registerDocsRoutes(mux)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
