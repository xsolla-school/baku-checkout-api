package main

import (
    "checkout-api/db"
    "checkout-api/handlers"
    "checkout-api/store"
    "log"
    "net/http"
    "os"
    "time"

    "github.com/joho/godotenv"
)

func main() {
    if err := godotenv.Load(); err != nil {
        log.Println("no .env file found, relying on real environment variables")
    }

    databaseURL := os.Getenv("DATABASE_URL")
    if databaseURL == "" {
        log.Fatal("DATABASE_URL is not set")
    }

    conn := db.Connect(databaseURL)
    defer conn.Close()
	//closes connection when app stops            

	

    itemStore := store.NewStore(conn)

	//! for week 2: load, database connections were established

    cacheTTL := 60 * time.Second
    cachedHandler := handlers.NewHandlerWithCache(itemStore, cacheTTL)
    handler := handlers.NewHandler(itemStore)

    http.HandleFunc("/items", cachedHandler.GetItems)
    http.HandleFunc("/items/", handler.GetItemByID)
    http.HandleFunc("/orders", handler.CreateOrder)
    http.HandleFunc("/users/", handler.GetUserOrders)
	http.HandleFunc("/signup", handler.Signup)

    http.HandleFunc("/user/cart/items/", func(w http.ResponseWriter, r *http.Request) {
        switch r.Method {
        case http.MethodPatch:
            handler.UpdateCartItem(w, r)
        case http.MethodDelete:
            handler.DeleteCartItem(w, r)
        default:
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
        }
    })

    http.HandleFunc("/user/orders", handler.CreateUserOrderFromCart)

    log.Println("Server running on :8080...")
    log.Fatal(http.ListenAndServe(":8080", nil))
}

//! EXERCISE 4: Implement caching for GetItems handler
//! EXERCISE 3 AND 1 : Create order and get item handlers were added
//! EXERCISE 2: Get user orders handler was added and you can see sceleton from the photo , our task is implement the exercises given on photo number 2, by orders without rush and understanding  


//! Week 2: HandleFunc signup handler was added