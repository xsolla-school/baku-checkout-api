package main

import (
	"checkout-api/models"
	"checkout-api/store"
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestConcurrentPurchase_NoOverselling(t *testing.T) {
	ctx := context.Background()

	conn, err := pgxpool.New(ctx, "host=localhost port=5432 user=postgres password=nihad#@!2006 dbname=postgres")
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	defer conn.Close()

	s := store.NewPostgresStore(conn)

	// Set up: one item with exactly 1 unit of stock.
	var itemID int
	err = conn.QueryRow(ctx,
		"insert into items (name, description, price, stock) values ($1, $2, $3, $4) returning id",
		"race-test-item", "test item for race condition", 1000, 1,
	).Scan(&itemID)
	if err != nil {
		t.Fatalf("failed to insert test item: %v", err)
	}

	// Two goroutines, both trying to buy the single unit.
	var wg sync.WaitGroup
	results := make([]error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, err := s.CreateOrder(ctx, 1, []models.LineItem{
				{ItemID: itemID, Quantity: 1, Price: 1000},
			}, 1000, "paid")
			results[idx] = err
		}(i)
	}

	wg.Wait()

	// Exactly one goroutine should succeed (nil error), the other should
	// get ErrInsufficientStock.
	successCount := 0
	insufficientCount := 0
	for _, err := range results {
		if err == nil {
			successCount++
		} else if errors.Is(err, store.ErrInsufficientStock) {
			insufficientCount++
		} else {
			t.Errorf("unexpected error: %v", err)
		}
	}

	if successCount != 1 {
		t.Errorf("expected exactly 1 successful purchase, got %d", successCount)
	}
	if insufficientCount != 1 {
		t.Errorf("expected exactly 1 ErrInsufficientStock, got %d", insufficientCount)
	}

	// Final check: stock should be exactly 0, never negative (which would
	// mean overselling happened).
	var finalStock int
	err = conn.QueryRow(ctx, "select stock from items where id = $1", itemID).Scan(&finalStock)
	if err != nil {
		t.Fatalf("failed to read final stock: %v", err)
	}
	if finalStock != 0 {
		t.Errorf("expected final stock to be 0, got %d", finalStock)
	}

	t.Logf("Results: successCount=%d, insufficientCount=%d, finalStock=%d", successCount, insufficientCount, finalStock)
}
