package main

import (
	"checkout-api/config"
	"checkout-api/internal/handlers"
	"checkout-api/internal/service"
	"checkout-api/internal/store"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func main() {

	fmt.Sprintln("Starting server on port 8080...")

	cfg, err := config.LoadConfig()

	if err != nil {
		log.Fatalf("Error loading config: %v", err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, cfg.DbURL)
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	newStore := store.NewStore(conn)
	svc := service.NewService(newStore, cfg)
	h := handlers.NewHandler(svc, cfg)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)
	mux.HandleFunc("PATCH /items/{id}", h.UpdateStock)

	//mux.HandleFunc("POST /user/orders", h.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)
	mux.HandleFunc("GET /users/{id}/orders", h.GetUserOrders)
	mux.HandleFunc("POST /orders/{id}", h.CancelOrder)

	mux.HandleFunc("POST /user/cart", h.CreateCart)
	//mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateCartItems)

	mux.HandleFunc("DELETE /user/cart", h.DeleteCart)

	mux.HandleFunc("POST /auth/signup", h.SignUpHandler)
	mux.HandleFunc("POST /auth/login", h.LoginHandler)
	mux.HandleFunc("POST /auth/refresh", h.RefreshHandler)

	cartHandler := http.HandlerFunc(h.GetUserCart)
	mux.Handle("GET /cart", h.AuthMiddleware(cartHandler))

	orderHandler := http.HandlerFunc(h.CreateOrder)
	mux.Handle("POST /orders", h.AuthMiddleware(orderHandler))

	registerDocsRoutes(mux)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
