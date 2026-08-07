package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"checkout-api/internal/config"
	"checkout-api/internal/services"
	store "checkout-api/internal/storage"
	handlers "checkout-api/internal/transport"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := config.LoadEnvFile(); err != nil {
		panic(err)
	}

	cfg, err := config.LoadServerConfig()
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		panic(err)
	}
	defer pool.Close()

	err = pool.Ping(ctx)
	if err != nil {
		panic(err)
	}
	fmt.Println("successfully connected to db")

	// s := store.NewInMemStore()
	postgresStore := store.NewPostgresStore(pool)
	itemService := services.NewItemService(postgresStore)
	cartService := services.NewCartService(postgresStore)
	orderService := services.NewOrderService(postgresStore)
	userService := services.NewUserService(postgresStore)
	authService := services.NewAuthService(postgresStore, cfg.JWTSigningSecret)
	h := handlers.NewHandler(handlers.HandlerDeps{
		ItemService:      itemService,
		CartService:      cartService,
		OrderService:     orderService,
		UserService:      userService,
		AuthService:      authService,
		JWTSigningSecret: cfg.JWTSigningSecret,
	})
	authMiddleware := h.AuthMiddleware

	http.Handle("PATCH /user/cart/items/{item_id}", authMiddleware(http.HandlerFunc(h.UpdateCartItem)))
	http.Handle("DELETE /user/cart/items/{item_id}", authMiddleware(http.HandlerFunc(h.RemoveCartItem)))
	http.Handle("GET /user/cart", authMiddleware(http.HandlerFunc(h.GetUserCart)))
	http.Handle("POST /user/cart", authMiddleware(http.HandlerFunc(h.CreateUserCartAndAddItems)))
	http.Handle("POST /user/orders", authMiddleware(http.HandlerFunc(h.CreateOrderFromCart)))
	http.HandleFunc("POST /signup", h.SignUp)
	http.HandleFunc("POST /login", h.Login)
	http.HandleFunc("POST /token", h.Token)

	http.HandleFunc("GET /items", h.GetItems)
	http.HandleFunc("GET /items/{item_id}", h.GetItemByID)

	fmt.Println("Server starting on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
