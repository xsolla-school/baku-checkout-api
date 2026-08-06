package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"checkout-api/internal/models"
	store "checkout-api/internal/storage"

	"github.com/jackc/pgx/v5"
)

const (
	databaseURL = "postgresql://postgres:postgres@localhost:5433/postgres"
	itemID      = 1
	userID      = 999
	startStock  = 1
)

type result struct {
	name string
	err  error
}

func main() {
	ctx := context.Background()

	conn, err := pgx.Connect(ctx, databaseURL)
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

			order, createErr := postgresStore.CreateOrder(ctx, userID, items, item.Price, "paid")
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
