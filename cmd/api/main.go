package main

import (
	"context"
	"log"
	"net/http"
	"os"

	"checkout-api/auth"
	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func main() {
	// load env vars from the .env file
	if err := godotenv.Load(); err != nil {
		log.Fatal("error loading .env file")
	}

	// passes JWT_SECRET to the unexported global variable in package auth
	auth.Init(os.Getenv("JWT_SECRET"))

	ctx := context.Background()

	// connect to postgres
	pgdb, err := pgxpool.New(ctx, os.Getenv("POSTGRES_URL"))
	if err != nil {
		panic(err)
	}
	if err := pgdb.Ping(ctx); err != nil {
		panic(err)
	}
	log.Println("successfully connected to postgres db")

	// connect to redis
	rdb := redis.NewClient(&redis.Options{
		Addr: os.Getenv("REDIS_ADDR"),
	})
	if err := rdb.Ping(ctx).Err(); err != nil {
		panic(err)
	}
	log.Println("successfully connected to redis db")

	// s := store.NewInMemStore()
	postgresStore := store.NewPostgresStore(pgdb)
	redisStore := store.NewRedisStore(rdb)
	h := handlers.NewHandler(postgresStore, redisStore) // inject postgres and redis

	// this is how middleware in go is used
	http.Handle("/user/cart/items/",
		auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				h.UpdateCartItem(w, r)
			case http.MethodDelete:
				h.RemoveCartItem(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})))

	http.Handle("/user/cart",
		auth.RequireAuth(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				h.GetUserCart(w, r)
			case http.MethodPost:
				h.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})))

	http.Handle("/user/orders",
		auth.RequireAuth(http.HandlerFunc(h.CreateOrderFromCart)))

	http.HandleFunc("/items", h.GetItems)
	http.HandleFunc("/items/", h.GetItemByID)

	http.HandleFunc("/signup", h.SignUp)
	http.HandleFunc("/login", h.Login)
	http.HandleFunc("/auth/refresh", h.Refresh)

	log.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
