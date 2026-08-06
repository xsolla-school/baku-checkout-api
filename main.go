package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"time"

	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func main() {
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgresql://postgres:postgres@localhost:5432/xsolla_ecommerce")
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	mongoCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	mongoClient, err := mongo.Connect(mongoCtx, options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		panic(err)
	}
	defer mongoClient.Disconnect(ctx)

	if err = mongoClient.Ping(mongoCtx, nil); err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to MongoDB")

	postgresStore := store.NewPostgresStore(conn)
	mongoDB := mongoClient.Database("xsolla_ecommerce")
	mongoReviewStore := store.NewMongoReviewStore(mongoDB)
	h := handlers.NewHandler(postgresStore, mongoReviewStore)

	err = godotenv.Load()
	if err != nil {
		log.Fatalf("Error loading .env file: %v", err)
	}

	cartItemsHandler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodPatch:
				h.UpdateCartItem(w, r)
			case http.MethodDelete:
				h.RemoveCartItem(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.Handle("/user/cart/items/", handlers.JWTMiddleware(cartItemsHandler))

	cartHandler := http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			switch r.Method {
			case http.MethodGet:
				h.GetUserCart(w, r)
			case http.MethodPost:
				h.CreateUserCartAndAddItems(w, r)
			default:
				http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			}
		})
	http.Handle("/user/cart", handlers.JWTMiddleware(cartHandler))

	orderHandler := http.HandlerFunc(h.CreateOrderFromCart)
	http.Handle("/user/orders", handlers.JWTMiddleware(orderHandler))

	http.HandleFunc("/items", h.GetItems)
	http.HandleFunc("/items/", h.GetItemByID)
	http.HandleFunc("/auth/signup", h.SignUp)
	http.HandleFunc("/auth/login", h.Login)
	http.HandleFunc("/token", h.RefreshToken)
	http.HandleFunc("/reviews", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPost:
			h.CreateReview(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	http.HandleFunc("/reviews/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			h.GetReviewByID(w, r)
		case http.MethodPut:
			h.UpdateReview(w, r)
		case http.MethodDelete:
			h.DeleteReview(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
