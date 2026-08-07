package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"checkout-api/store/cache"
	_ "checkout-api/store/cache"
	"context"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/joho/godotenv"
	"log"
	"log/slog"
	"net/http"
	"os"
)

var logger = slog.Default()

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	ctx := context.Background()
	connString := fmt.Sprintf("host=localhost port=5432 user=%s password=%s dbname=checkout sslmode=disable",
		os.Getenv("DB_USERNAME"), os.Getenv("DB_PASSWORD"))

	conn, err := pgx.Connect(ctx, connString)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	ctx = context.Background()

	rdb := cache.NewRedisClient("localhost:6379", "", 0)

	if err := rdb.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}

	logger.Info("Redis connection established")

	cacheStorage := cache.NewRedisStorage(rdb)

	fmt.Println("Connected to PostgreSQL")

	itemStore := store.NewPostgresStore(conn)

	r := chi.NewRouter()
	handler := handlers.NewHandler(itemStore, cacheStorage)

	r.Get("/items", handler.GetItems)
	r.Get("/item/{id}", handler.GetItem)
	r.Patch("/item/{id}", handler.IncreaseItemStock)

	//http.ListenAndServe(":8080", r)

	//r.Post("/orders", handler.CreateOrder)
	r.Get("/user/{id}/orders", handler.GetOrdersByUserId)
	r.Get("/user/cart", handler.GetUserCart)
	r.Post("/user/cart", handler.CreateUserCartAndAddItems)
	r.Patch("/user/cart/items/{id}", handler.UpdateQuantityOfItem)
	r.Delete("/user/cart/items/{id}", handler.RemoveItem)
	r.Post("/sign-up", handler.SignUp)
	r.Post("/sign-in", handler.SignIn)
	r.Post("/refresh", handler.Refresh)

	//r.Post("/user/orders", handler.PlaceOrder)

	log.Fatal(http.ListenAndServe(":8081", r))
}
