package main

import (
	"checkout-api/api"
	"checkout-api/internal/auth"
	"checkout-api/internal/config"
	"checkout-api/internal/services"
	"checkout-api/internal/storage/postgres"
	"checkout-api/internal/storage/redis"
	"checkout-api/internal/transport/http/handler"
	"checkout-api/internal/transport/http/middleware"
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
	
	"github.com/joho/godotenv"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: No .env file found, using system environment variables")
	}
	
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	
	
	pool, err := postgres.NewPool(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("connect to db: %v", err)
	}
	defer pool.Close()
	
	// Redis
	redisClient, err := redis.NewClient(cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("connect to redis: %v", err)
	}
	defer redisClient.Close()
	
	tokenManager, err := auth.NewTokenManager(15*time.Minute, 7*24*time.Hour)
	if err != nil {
		log.Fatalf("init token manager: %v", err)
	}
	
	
	itemRepo := postgres.NewItemRepository(pool)
	cartRepo := postgres.NewCartRepository(pool)
	orderRepo := postgres.NewOrderRepository(pool)
	userRepo := postgres.NewUserRepository(pool)
	refreshRepo := postgres.NewRefreshTokenRepository(redisClient)
	
	itemService := services.NewItemService(itemRepo)
	cartService := services.NewCartService(cartRepo)
	orderService := services.NewOrderService(orderRepo)
	authService := services.NewAuthService(userRepo, refreshRepo, tokenManager)
	itemHandler := handler.NewItemHandler(itemService)
	cartHandler := handler.NewCartHandler(cartService)
	orderHandler := handler.NewOrderHandler(orderService)
	authHandler := middleware.NewAuthHandler(authService)
	
	requireAuth := middleware.Auth(tokenManager)
	
	http.HandleFunc("POST /items", itemHandler.CreateItem)
	http.HandleFunc("GET /items", itemHandler.FilterItemsByCategoryAndSortBy)
	http.HandleFunc("GET /items/{id}", itemHandler.GetItemByID)
	http.HandleFunc("DELETE /items/{id}", itemHandler.Delete)
	http.HandleFunc("PATCH /items/{id}", itemHandler.PatchItem)
	
	http.HandleFunc("POST /auth/register", authHandler.Register)
	http.HandleFunc("POST /auth/login", authHandler.Login)
	http.HandleFunc("POST /auth/refresh", authHandler.Refresh)
	http.Handle("POST /auth/logout", requireAuth(http.HandlerFunc(authHandler.Logout)))
	
	http.Handle("POST /user/cart/items", requireAuth(http.HandlerFunc(cartHandler.AddCartItem)))
	http.Handle("GET /user/cart", requireAuth(http.HandlerFunc(cartHandler.GetCart)))
	http.Handle("PATCH /user/cart/items/{id}", requireAuth(http.HandlerFunc(cartHandler.PatchItem)))
	http.Handle("DELETE /user/cart/items/{id}", requireAuth(http.HandlerFunc(cartHandler.DeleteItem)))
	http.Handle("DELETE /user/cart", requireAuth(http.HandlerFunc(cartHandler.ClearCart)))
	
	http.Handle("POST /user/orders", requireAuth(http.HandlerFunc(orderHandler.Create)))
	http.Handle("GET /orders/{id}", requireAuth(http.HandlerFunc(orderHandler.Get)))
	http.Handle("GET /users/{id}/orders", requireAuth(http.HandlerFunc(orderHandler.GetOrderHistoryByUserID)))
	http.Handle("DELETE /orders/{id}", requireAuth(http.HandlerFunc(orderHandler.CancelOrder)))
	
	yamlFS, err := fs.Sub(api.OpenAPI, ".")
	if err != nil {
		log.Fatal(err)
	}
	
	http.Handle(
		"/openapi/",
		http.StripPrefix(
			"/openapi/",
			http.FileServer(http.FS(yamlFS)),
		),
	)
	
	http.Handle(
		"/swagger/",
		httpSwagger.Handler(
			httpSwagger.URL("http://localhost:"+cfg.Port+"/openapi/openapi.yaml"),
		),
	)
	
	log.Printf("Listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, middleware.Chain(http.DefaultServeMux, middleware.Recover, middleware.Logging)))
}