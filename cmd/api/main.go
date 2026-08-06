package main

import (
	"database/sql"
	"log"
	"net/http"
	"os"

	"checkout-api/handlers"
	"checkout-api/middleware"
	"checkout-api/store"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PATCH, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Idempotency-Key, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusOK)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("Notice: No .env file found; reading system environment variables directly")
	}

	connStr := os.Getenv("DB_CONN")
	if connStr == "" {
		log.Fatal("Fatal: DB_CONN environment variable is required but missing")
	}

	if os.Getenv("JWT_SECRET") == "" {
		log.Fatal("Fatal: JWT_SECRET environment variable is required but missing")
	}

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatalf("Failed to open database connection: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		log.Fatalf("Failed to establish PostgreSQL connection: %v", err)
	}

	log.Println("Connected to PostgreSQL successfully!")

	itemStore := store.NewStore(db)
	handler := handlers.NewHandler(itemStore)

	mux := http.NewServeMux()

	// Public Catalog & Auth Routes
	mux.HandleFunc("/items", handler.GetItems)
	mux.HandleFunc("/items/", handler.GetItemById)
	mux.HandleFunc("/register", handler.Register)
	mux.HandleFunc("/login", handler.Login)

	// Protected User & Cart Routes
	mux.HandleFunc("/user/cart/items/", middleware.AuthMiddleware(handler.CartItems))
	mux.HandleFunc("/user/orders", middleware.AuthMiddleware(handler.PlaceUserOrder))

	// Protected Order History Route
	mux.HandleFunc("/user/orders/history", middleware.AuthMiddleware(handler.GetUserOrders))

	// Root Static File Handler (Strict 404 check prevents fallback bugs)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		http.ServeFile(w, r, "index.html")
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server listening on port :%s...", port)
	log.Fatal(http.ListenAndServe(":"+port, corsMiddleware(mux)))
}
