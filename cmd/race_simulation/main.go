package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"sync"

	"checkout-api/internal/models"
	store "checkout-api/internal/storage"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

const (
	itemID      = 1
	userID      = 999
	startStock  = 1
)

type Config struct {
	DatabaseURL string `env:"DATABASE_URL"`
}

type result struct {
	name string
	err  error
}

func main() {
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("failed to load .env: %v", err)
	}

	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("failed to connect to postgres: %v", err)
	}
	defer conn.Close(ctx)

	postgresStore := store.NewPostgresStore(conn)

	item, err := postgresStore.GetItem(ctx, itemID)
	if err != nil {
		log.Fatalf("failed to get item: %v", err)
	}

	_, err = conn.Exec(ctx, "update items set stock = $1 where id = $2", startStock, itemID)
	if err != nil {
		log.Fatalf("failed to reset stock: %v", err)
	}

	fmt.Printf("Stock reset to %d for item %d\n", startStock, itemID)
	fmt.Println("Starting two goroutines that both try to buy the same item")

	items := []models.LineItem{
		{
			ItemID:   item.ID,
			Quantity: 1,
			Price:    item.Price,
		},
	}

	start := make(chan struct{})
	results := make(chan result, 2)
	var wg sync.WaitGroup

	for i := 1; i <= 2; i++ {
		wg.Add(1)

		go func(workerID int) {
			defer wg.Done()

			name := fmt.Sprintf("goroutine-%d", workerID)
			<-start

			workerConn, connectErr := pgx.Connect(ctx, cfg.DatabaseURL)
			if connectErr != nil {
				results <- result{name: name, err: fmt.Errorf("connect worker db: %w", connectErr)}
				return
			}
			defer workerConn.Close(ctx)

			workerStore := store.NewPostgresStore(workerConn)

			order, createErr := workerStore.CreateOrder(ctx, userID, items, item.Price, "paid")
			if createErr != nil {
				results <- result{name: name, err: createErr}
				return
			}

			fmt.Printf("%s succeeded with order id %d\n", name, order.ID)
			results <- result{name: name, err: nil}
		}(i)
	}

	close(start)
	wg.Wait()
	close(results)

	successCount := 0
	failureCount := 0

	for result := range results {
		if result.err != nil {
			failureCount++
			fmt.Printf("%s failed: %v\n", result.name, result.err)
			continue
		}

		successCount++
	}

	finalItem, err := postgresStore.GetItem(ctx, itemID)
	if err != nil {
		log.Fatalf("failed to get final item stock: %v", err)
	}

	fmt.Println()
	fmt.Printf("Success count: %d\n", successCount)
	fmt.Printf("Failure count: %d\n", failureCount)
	fmt.Printf("Final stock for item %d: %d\n", itemID, finalItem.Stock)
	fmt.Println("Expected result with SELECT FOR UPDATE: 1 success, 1 failure, final stock 0")
}

func loadConfig() (*Config, error) {
	databaseURL, err := requireEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}

	return &Config{
		DatabaseURL: databaseURL,
	}, nil
}

func requireEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}

	return value, nil
}
