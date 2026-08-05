package main

import (
	"checkout-api/api"
	"checkout-api/internal/services"
	"checkout-api/internal/storage/postgres"
	"checkout-api/internal/transport/http/handler"
	"checkout-api/pkg/config"
	"context"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	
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
	
	//s := memory.New()
	//seed(s)
	
	itemRepo := postgres.NewItemRepository(pool)
	cartRepo := postgres.NewCartRepository(pool)
	orderRepo := postgres.NewOrderRepository(pool)
	
	// services
	itemService := services.NewItemService(itemRepo)
	cartService := services.NewCartService(cartRepo)
	orderService := services.NewOrderService(orderRepo)
	
	// handlers
	itemHandler := handler.NewItemHandler(itemService)
	cartHandler := handler.NewCartHandler(cartService)
	orderHandler := handler.NewOrderHandler(orderService)
	
	// A) Items
	http.HandleFunc("POST /items", itemHandler.CreateItem)
	http.HandleFunc("GET /items", itemHandler.FilterItemsByCategoryAndSortBy)
	http.HandleFunc("GET /items/{id}", itemHandler.GetItemByID)
	http.HandleFunc("DELETE /items/{id}", itemHandler.Delete)
	http.HandleFunc("PATCH /items/{id}", itemHandler.PatchItem)
	
	// B) Cart
	http.HandleFunc("POST /user/cart/items", cartHandler.AddCartItem)
	http.HandleFunc("GET /user/cart", cartHandler.GetCart)
	http.HandleFunc("PATCH /user/cart/items/{id}", cartHandler.PatchItem)
	http.HandleFunc("DELETE /user/cart/items/{id}", cartHandler.DeleteItem)
	//optional
	http.HandleFunc("DELETE /user/cart", cartHandler.ClearCart)
	
	// C) Orders
	http.HandleFunc("POST /user/orders", orderHandler.Create)
	http.HandleFunc("GET /orders/{id}", orderHandler.Get)
	http.HandleFunc("GET /users/{id}/orders", orderHandler.GetOrderHistoryByUserID)
	//optional
	http.HandleFunc("DELETE /orders/{id}", orderHandler.CancelOrder)
	
	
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
	log.Fatal(http.ListenAndServe(":"+cfg.Port, nil))
}

//func seed(s *memory.Store) {
//	s.CreateItem("Wireless Mouse", "electronics", 19.99, 100)
//	s.CreateItem("Mechanical Keyboard", "electronics", 79.99, 50)
//	s.CreateItem("USB-C Cable", "electronics", 9.99, 200)
//	s.CreateItem("Notebook", "stationery", 2.50, 300)
//	s.CreateItem("Ballpoint Pen", "stationery", 0.99, 500)
//}
