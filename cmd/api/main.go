package main

import (
	handlers2 "checkout-api/internal/handler"
	"checkout-api/internal/repository/memory"
	"checkout-api/internal/repository/postgres"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	
	"github.com/joho/godotenv"
)

func main() {
	
	if err := godotenv.Load(); err != nil {
		log.Fatal("Couldn't load env variables")
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	
	defer stop()
	
	pool, err := postgres.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("connect to db: %v", err)
	}
	defer pool.Close()
	s := memory.New()
	seed(s)
	
	items := handlers2.NewItemHandler(s)
	cart := handlers2.NewCartHandler(s)
	orders := handlers2.NewOrderHandler(s)
	
	// A) Items
	http.HandleFunc("POST /items", items.Create)
	http.HandleFunc("GET /items", items.List)
	http.HandleFunc("GET /items/{id}", items.Get)
	http.HandleFunc("PUT /items/{id}", items.Replace)
	http.HandleFunc("PATCH /items/{id}", items.Patch)
	http.HandleFunc("DELETE /items/{id}", items.Delete)
	
	// B) Cart
	http.HandleFunc("POST /user/cart/items", cart.AddItem)
	http.HandleFunc("GET /user/cart", cart.GetCart)
	http.HandleFunc("PATCH /user/cart/items/{id}", cart.PatchItem)
	http.HandleFunc("DELETE /user/cart/items/{id}", cart.DeleteItem)
	//optional
	http.HandleFunc("DELETE /user/cart", cart.ClearCart)
	
	// C) Orders
	http.HandleFunc("POST /user/orders", orders.Create)
	http.HandleFunc("GET /orders/{id}", orders.Get)
	http.HandleFunc("GET /users/{id}/orders", orders.ListForUser)
	//optional
	http.HandleFunc("DELETE /orders/{id}", orders.Cancel)
	
	log.Println("Listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func seed(s *memory.Store) {
	s.CreateItem("Wireless Mouse", "electronics", 19.99, 100)
	s.CreateItem("Mechanical Keyboard", "electronics", 79.99, 50)
	s.CreateItem("USB-C Cable", "electronics", 9.99, 200)
	s.CreateItem("Notebook", "stationery", 2.50, 300)
	s.CreateItem("Ballpoint Pen", "stationery", 0.99, 500)
}
