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

	mux.HandleFunc("POST /auth/signup", h.SignUpHandler)
	mux.HandleFunc("POST /auth/login", h.LoginHandler)
	mux.HandleFunc("POST /auth/refresh", h.RefreshHandler)

	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)

	mux.Handle("GET /user/cart", h.AuthMiddleware(http.HandlerFunc(h.GetUserCart)))
	mux.Handle("POST /user/cart", h.AuthMiddleware(http.HandlerFunc(h.CreateCart)))
	mux.Handle("PATCH /user/cart/items/{id}", h.AuthMiddleware(http.HandlerFunc(h.UpdateCartItems)))
	mux.Handle("DELETE /user/cart", h.AuthMiddleware(http.HandlerFunc(h.DeleteCart)))
	mux.Handle("POST /users/{id}/orders", h.AuthMiddleware(http.HandlerFunc(h.GetUserOrders)))
	mux.Handle("POST /user/orders", h.AuthMiddleware(http.HandlerFunc(h.CreateOrder)))

	mux.Handle("PATCH /items/{id}", h.AuthMiddleware(http.HandlerFunc(h.UpdateStock)))

	mux.Handle("GET /orders/{id}", h.AuthMiddleware(http.HandlerFunc(h.GetOrderByID)))
	mux.Handle("POST /orders/{id}", h.AuthMiddleware(http.HandlerFunc(h.CancelOrder)))

	registerDocsRoutes(mux)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
