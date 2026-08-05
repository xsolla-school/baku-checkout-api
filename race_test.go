package main

import (
	"context"
	"fmt"
	"log"
	"sync"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()
	connStr := "postgresql://postgres:12345@localhost:5432/Checkout_Api"

	itemID := 1
	quantity := 1

	var wg sync.WaitGroup
	results := make([]string, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(goroutineID int) {
			defer wg.Done()

			conn, err := pgx.Connect(ctx, connStr)
			if err != nil {
				log.Printf("goroutine %d: connect error: %v", goroutineID, err)
				return
			}
			defer conn.Close(ctx)

			tx, err := conn.Begin(ctx)
			if err != nil {
				log.Printf("goroutine %d: begin error: %v", goroutineID, err)
				return
			}
			defer tx.Rollback(ctx)

			var stock int
			err = tx.QueryRow(ctx,
				"SELECT stock FROM items WHERE id = $1 FOR UPDATE",
				itemID,
			).Scan(&stock)
			if err != nil {
				log.Printf("goroutine %d: select error: %v", goroutineID, err)
				return
			}

			if stock < quantity {
				results[goroutineID] = fmt.Sprintf("goroutine %d: NOT enough stock (%d), skipping", goroutineID, stock)
				return
			}

			_, err = tx.Exec(ctx,
				"UPDATE items SET stock = stock - $1 WHERE id = $2",
				quantity, itemID,
			)
			if err != nil {
				log.Printf("goroutine %d: update error: %v", goroutineID, err)
				return
			}

			if err := tx.Commit(ctx); err != nil {
				results[goroutineID] = fmt.Sprintf("goroutine %d: commit failed (blocked by FOR UPDATE): %v", goroutineID, err)
				return
			}

			results[goroutineID] = fmt.Sprintf("goroutine %d: SUCCESS, bought 1 item (stock was %d)", goroutineID, stock)
		}(i)
	}

	wg.Wait()

	for _, r := range results {
		if r != "" {
			fmt.Println(r)
		}
	}
}
