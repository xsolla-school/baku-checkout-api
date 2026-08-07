package main

import (
	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"
	"context"
	"log"
	"net/http"
	"os"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	//itemStore := store.PostgresStore{}.NewPostgres
	err := godotenv.Load()
	if err != nil {
		log.Println("env file not found")
	}
	ctx := context.Background()
	conn, err := pgxpool.New(ctx, os.Getenv("DB_STRING"))
	if err != nil {
		panic(err)
	}

	defer conn.Close()
	postgreStore := store.NewPostgresStore(conn)
	handler := handlers.NewHandler(postgreStore)

	http.Handle("/user/cart", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			handler.GetUserCart(w, r)
		case http.MethodPost:
			handler.CreateUserCartAndAddItems(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	http.HandleFunc("/login", handler.Login)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.Handle("/user/orders", middleware.AuthMiddleware(http.HandlerFunc(handler.CreateOrder)))
	http.HandleFunc("/users/", handler.GetOrderHistory)
	// http.HandleFunc əvəzinə http.Handle istifadə edirik
	http.Handle("/user/cart/items/", middleware.AuthMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodPatch:
			handler.UpdateCartItem(w, r)
		case http.MethodDelete:
			handler.DeleteCartItem(w, r)
		default:
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		}
	})))
	http.HandleFunc("/user/signup", handler.SignUp)
	http.HandleFunc("/token", handler.RefreshToken)
	log.Println("Server :8080 portunda işə düşdü...")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
