package store

import (
	"context"
	"errors"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPurchaseItemPreventsOverselling(t *testing.T) {
	ctx := context.Background()

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		databaseURL =
			"postgres://postgres:postgres@localhost:5432/postgres"
	}

	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	var itemID int

	err = pool.QueryRow(
		ctx,
		`INSERT INTO items (
			name,
			description,
			price,
			stock
		)
		VALUES (
			'Race Test Item',
			'Temporary item used by concurrency test',
			100,
			1
		)
		RETURNING id`,
	).Scan(&itemID)
	if err != nil {
		t.Fatal(err)
	}

	defer pool.Exec(
		ctx,
		`DELETE FROM items WHERE id = $1`,
		itemID,
	)

	start := make(chan struct{})
	results := make(chan error, 2)

	var wg sync.WaitGroup
	wg.Add(2)

	buy := func() {
		defer wg.Done()

		// Both goroutines wait here so they start together.
		<-start

		results <- purchaseItem(
			ctx,
			pool,
			itemID,
			1,
		)
	}

	go buy()
	go buy()

	close(start)

	wg.Wait()
	close(results)

	var successfulPurchases int32
	var rejectedPurchases int32

	for err := range results {
		switch {
		case err == nil:
			atomic.AddInt32(&successfulPurchases, 1)

		case errors.Is(err, ErrOutOfStock):
			atomic.AddInt32(&rejectedPurchases, 1)

		default:
			t.Fatalf("unexpected purchase error: %v", err)
		}
	}

	if successfulPurchases != 1 {
		t.Errorf(
			"successful purchases = %d, want 1",
			successfulPurchases,
		)
	}

	if rejectedPurchases != 1 {
		t.Errorf(
			"rejected purchases = %d, want 1",
			rejectedPurchases,
		)
	}

	var finalStock int

	err = pool.QueryRow(
		ctx,
		`SELECT stock FROM items WHERE id = $1`,
		itemID,
	).Scan(&finalStock)
	if err != nil {
		t.Fatal(err)
	}

	if finalStock != 0 {
		t.Errorf("final stock = %d, want 0", finalStock)
	}
}
