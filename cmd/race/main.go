package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

//? what is going on under the hood
// race: both transactions read stock = 1, both pass the stock >= 1 check, both run the UPDATE.
// The second UPDATE re-reads the row and computes stock - 1 off the committed 0 → -1. Two buyers,
// one item → oversold. Classic TOCTOU (Time of Check, Time of Use).

// locked: the first SELECT ... FOR UPDATE locks the row. The second one blocks until the first commits,
// then re-reads the row and sees stock = 0 → rejected. This is the fix: it serializes the read-check-update
// so the second buyer sees the winner's effect.

const (
	dsn      = "postgresql://postgres:postgres@localhost:5432/postgres"
	itemID   = 1
	quantity = 1
)

func buy(ctx context.Context, pool *pgxpool.Pool, mode string, start <-chan struct{}, results chan<- string) {
	<-start //? released below using close(). Both goroutines start simultaneously (gives them proper headstart)

	tx, err := pool.Begin(ctx)
	if err != nil {
		results <- fmt.Sprintf("begin error: %v", err)
		return
	}
	defer tx.Rollback(ctx) // rollback doesn't change anything after a commit, therefore it's safe to defer it

	var stock int
	query := "SELECT stock FROM items WHERE id = $1"
	if mode == "locked" {
		query += " FOR UPDATE"
	}
	if err := tx.QueryRow(ctx, query, itemID).Scan(&stock); err != nil {
		results <- fmt.Sprintf("select error: %v", err)
		return
	}

	// done so that a goroutine doesn't write to db before the other reads the stock, evens them out so to say
	time.Sleep(50 * time.Millisecond)

	if stock < quantity {
		results <- fmt.Sprintf("REJECTED: only %d left, wanted %d", stock, quantity)
		return
	}

	if _, err := tx.Exec(ctx,
		"UPDATE items SET stock = stock - $1 WHERE id = $2", quantity, itemID); err != nil {
		results <- fmt.Sprintf("update error: %v", err)
		return
	}
	if err := tx.Commit(ctx); err != nil {
		results <- fmt.Sprintf("commit error: %v", err)
		return
	}
	results <- "SOLD: 1 unit deducted"
}

func runDemo(ctx context.Context, pool *pgxpool.Pool, mode string) {
	// reset item stock back to 1
	if _, err := pool.Exec(ctx, "UPDATE items SET stock = 1 WHERE id = $1", itemID); err != nil {
		log.Fatal(err)
	}

	start := make(chan struct{}) // empty struct, bc it serves as a signal (empty struct has literally no size)
	results := make(chan string, 2) // an idiomatic way to return errors from a goroutine in Go
	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); buy(ctx, pool, mode, start, results) }()
	go func() { defer wg.Done(); buy(ctx, pool, mode, start, results) }()

	close(start) // release both goroutines simultaneously
	wg.Wait() // wait until all waitgroups are done
	close(results) // close results so that the loop underneath doesn't block the main goroutine forever

	fmt.Printf("\n--- mode: %s ---\n", mode)
	for r := range results {
		fmt.Println(r)
	}

	// show the final stock after the sales
	var final int
	pool.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1", itemID).Scan(&final)
	fmt.Printf("final stock = %d (started at 1)\n", final)
}

func main() {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	runDemo(ctx, pool, "race")   // no lock  -> expect overselling
	runDemo(ctx, pool, "locked") // a row-level FOR UPDATE pessimistic lock -> expect exactly 1 sold
}
