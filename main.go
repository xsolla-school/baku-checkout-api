package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {

	connStr := "host=localhost port=5432 user=postgres password=Ismayil123 dbname=Go sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to open DB: %v", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatalf("Failed to connect to PostgreSQL: %v", err)
	}

	log.Println("Connected to PostgreSQL successfully!")
	itemStore := store.NewStore(db)
	handler := handlers.NewHandler(itemStore)

	mux := http.NewServeMux()

	mux.HandleFunc("/items", handler.GetItems)
	mux.HandleFunc("/items/", handler.GetItemById)

	mux.HandleFunc("/user/cart/items/", handler.CartItems)

	mux.HandleFunc("/orders", handler.CreateOrder)
	mux.HandleFunc("/user/orders", handler.PlaceUserOrder)
	mux.HandleFunc("/users/", handler.History)
	mux.HandleFunc("/register", handler.Register)
	mux.HandleFunc("/login", handler.Login)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	log.Fatal(http.ListenAndServe(":8080", corsMiddleware(mux)))
}
