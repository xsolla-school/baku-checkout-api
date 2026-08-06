package services

import (
	"context"
	"os"
	"sync"
	"testing"
	"time"
	
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestSelectForUpdatePreventsOverselling(t *testing.T) {
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		t.Skip("DATABASE_URL is not set")
	}
	
	ctx := context.Background()
	db, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	
	// Arrange: one item with only one unit in stock.
	itemID := "race-test-" + uuid.NewString()
	_, err = db.Exec(ctx, `INSERT INTO items (id, name, category, price, stock)
VALUES ($1, 'Laptop', 'Electronics', 1000, 1)`, itemID)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Exec(ctx, `DELETE FROM items WHERE id = $1`, itemID)
	
	start := make(chan struct{})
	results := make(chan bool, 2)
	var wg sync.WaitGroup
	
	buy := func() {
		defer wg.Done()
		<-start // Both buyers start together.
		
		tx, err := db.Begin(ctx)
		if err != nil {
			t.Error(err)
			return
		}
		defer tx.Rollback(ctx)
		
		// Only one transaction can lock and inspect this item at a time.
		var stock int
		err = tx.QueryRow(ctx, `SELECT stock FROM items WHERE id = $1 FOR UPDATE`, itemID,
		).Scan(&stock)
		if err != nil {
			t.Error(err)
			return
		}
		
		if stock == 0 {
			results <- false
			return
		}
		
		// Keep the lock briefly so the other buyer has to wait.
		time.Sleep(100 * time.Millisecond)
		
		_, err = tx.Exec(ctx,
			`UPDATE items SET stock = stock - 1 WHERE id = $1`, itemID,
		)
		if err != nil {
			t.Error(err)
			return
		}
		if err := tx.Commit(ctx); err != nil {
			t.Error(err)
			return
		}
		
		results <- true
	}
	
	// Act: two buyers try to buy the single item concurrently.
	wg.Add(2)
	go buy()
	go buy()
	close(start)
	wg.Wait()
	close(results)
	
	successes := 0
	for success := range results {
		if success {
			successes++
		}
	}
	
	// Assert: one buyer succeeds and stock never goes below zero.
	var finalStock int
	if err := db.QueryRow(ctx, `SELECT stock FROM items WHERE id = $1`, itemID, ).
		Scan(&finalStock); err != nil {
		t.Fatal(err)
	}
	
	if successes != 1 {
		t.Fatalf("expected 1 successful purchase, got %d", successes)
	}
	if finalStock != 0 {
		t.Fatalf("expected stock 0, got %d", finalStock)
	}
}
