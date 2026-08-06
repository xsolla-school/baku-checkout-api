package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"checkout-api/internal/jwt_validator"
	"checkout-api/internal/services"
	"checkout-api/internal/storage"
	"checkout-api/internal/transport"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()

	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		log.Fatal("DATABASE_URL is not set")
	}

	jwt_validator.Secret = os.Getenv("JWT_SECRET")
	if jwt_validator.Secret == "" {
		log.Fatal("JWT_SECRET is not set")
	}

	conn, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v\n", err)
	}
	defer conn.Close()

	fmt.Println("Successfully connected to PostgreSQL Pool")

	postgresStore := storage.NewPostgresStore(conn)

	go postgresStore.StartGarbageCollector(ctx) // Start the garbage collector in the background

	orderSvc := services.NewOrderService(postgresStore)
	cartSvc := services.NewCartService(postgresStore)
	h := transport.NewHandler(postgresStore, orderSvc, cartSvc)

	mux := http.NewServeMux()
	h.RegisterRoutes(mux)

	log.Println("Server listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
