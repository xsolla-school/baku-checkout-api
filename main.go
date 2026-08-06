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
	"log"
	"log/slog"
	"net/http"
)

var logger = slog.Default()

func main() {
	//jdbc:postgresql://localhost:5432/checkout
	//postgres://postgres:YOUR_PASSWORD@localhost:5432/checkout?sslmode=disable
	//db, err := sql.Open("pgx", "host=localhost,port=5432,user=postgres,sslmode=disable,dbname=checkout")
	//if err != nil {
	//	panic(err)
	//}
	//db.Ping()
	//defer db.Close()
	//fmt.Println("Connected to PostgreSQL")
	//
	//itemStore := store.NewStore()
	//r := chi.NewRouter()
	//handler := handlers.NewHandler(itemStore)
	//r.Get("/items", handler.GetItems)
	//r.Get("/items/{id}", handler.GetItem)
	//
	ctx := context.Background()

	conn, err := pgx.Connect(ctx,
		"host=localhost port=5432 user=postgres password=12345 dbname=checkout sslmode=disable")
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	//var rdb *redis.Client
	//rdb = cache.NewRedisClient("localhost:6379", "", 0)
	//logger.Info("database connection established")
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

	//r.Post("/user/orders", handler.PlaceOrder)

	log.Fatal(http.ListenAndServe(":8081", r))
}
