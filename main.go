package main

import (
	"checkout-api/handlers"
	"checkout-api/service"
	"checkout-api/store"
	"context"
	"fmt"
	"log"
	"net/http"

	"github.com/jackc/pgx/v5"
)

func main() {

	fmt.Sprintln("Starting server on port 8080...")

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, "postgresql://dev:dev@localhost:5432/checkout")
	if err != nil {
		panic(err)
	}

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	postgresStore := store.NewPostgresStore(conn)
	svc := service.NewService(postgresStore)
	h := handlers.NewHandler(svc)

	//newStore := store.NewStore()
	//newStore.StartCartCleanupJob()

	//handler := handlers.NewHandler(newStore)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /items", h.GetItems)
	mux.HandleFunc("GET /items/{id}", h.GetItemByID)
	mux.HandleFunc("PATCH /items/{id}", h.UpdateStock)

	mux.HandleFunc("POST /user/orders", h.CreateOrder)
	mux.HandleFunc("GET /orders/{id}", h.GetOrderByID)
	mux.HandleFunc("GET /users/{id}/orders", h.GetUserOrders)
	mux.HandleFunc("POST /orders/{id}", h.CancelOrder)

	mux.HandleFunc("POST /user/cart", h.CreateCart)
	mux.HandleFunc("GET /user/cart", h.GetUserCart)
	mux.HandleFunc("PATCH /user/cart/items/{id}", h.UpdateCartItems)

	mux.HandleFunc("DELETE /user/cart", h.DeleteCart)

	registerDocsRoutes(mux)

	log.Fatal(http.ListenAndServe(":8080", mux))
}
