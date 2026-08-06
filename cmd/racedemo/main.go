package main

import (
	"context"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const dsn = "postgresql://postgres:postgres@localhost:5432/postgres"

const (
	qty          = 1                      // each goroutine tries to buy this many units
	initialStock = 1                      // the demo item has exactly one unit
	naiveDelay   = 100 * time.Millisecond // forces the naive race to interleave
	lockHold     = 50 * time.Millisecond  // time spent "processing" while holding the lock
)

func main() {
	ctx := context.Background()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("creating pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		log.Fatalf("db unreachable (%s): %v", dsn, err)
	}

	itemID, err := createDemoItem(ctx, pool)
	if err != nil {
		log.Fatalf("creating demo item: %v", err)
	}
	defer cleanup(ctx, pool, itemID)

	runDemo(pool, itemID, "NAIVE (check-then-act, no lock)", false)
	runDemo(pool, itemID, "SELECT ... FOR UPDATE (row lock)", true)
}

func createDemoItem(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	var id int
	err := pool.QueryRow(ctx,
		"INSERT INTO items (name, description, price, stock) VALUES ('Race Demo Item', 'temporary item for the race-condition demo', 100, $1) RETURNING id",
		initialStock).Scan(&id)
	return id, err
}

func cleanup(ctx context.Context, pool *pgxpool.Pool, itemID int) {
	if _, err := pool.Exec(ctx, "DELETE FROM items WHERE id = $1", itemID); err != nil {
		log.Printf("cleanup: deleting demo item: %v", err)
	}
	if _, err := pool.Exec(ctx, "ANALYZE items"); err != nil {
		log.Printf("cleanup: analyze items: %v", err)
	}
}

// runDemo resets the item to 1 unit, then launches two goroutines that both try
// to buy it at the same instant, and reports how many succeeded.
func runDemo(pool *pgxpool.Pool, itemID int, title string, forUpdate bool) {
	ctx := context.Background()

	if _, err := pool.Exec(ctx, "UPDATE items SET stock = $2 WHERE id = $1", itemID, initialStock); err != nil {
		log.Fatalf("resetting stock: %v", err)
	}

	fmt.Printf("\n=== %s ===\n", title)

	start := make(chan struct{}) // barrier: both goroutines fire at the same instant
	var wg sync.WaitGroup
	results := make(chan bool, 2)

	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(gid int) {
			defer wg.Done()
			<-start
			ok, err := purchase(ctx, pool, itemID, qty, fmt.Sprintf("g%d", gid), forUpdate)
			if err != nil {
				fmt.Printf("  g%d: ERROR: %v\n", gid, err)
				return
			}
			results <- ok
		}(i)
	}

	close(start)
	wg.Wait()
	close(results)

	succeeded := 0
	for ok := range results {
		if ok {
			succeeded++
		}
	}

	stock, err := finalStock(ctx, pool, itemID)
	if err != nil {
		log.Fatalf("reading final stock: %v", err)
	}

	fmt.Printf("  result: succeeded %d/2, final stock = %d\n", succeeded, stock)
	if !forUpdate && succeeded == 2 && stock < 0 {
		fmt.Println("  *** OVERSOLD: two purchases succeeded for a single item ***")
	}
}

// purchase buys qty units inside a transaction. With forUpdate=true it locks the
// item row with SELECT ... FOR UPDATE; otherwise it uses a plain read (the
// classic buggy check-then-act pattern).
func purchase(ctx context.Context, pool *pgxpool.Pool, itemID, qty int, label string, forUpdate bool) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, fmt.Errorf("begin: %w", err)
	}
	defer tx.Rollback(context.Background())

	query := "SELECT stock FROM items WHERE id = $1"
	if forUpdate {
		query += " FOR UPDATE"
	}

	lockStart := time.Now()
	var stock int
	if err := tx.QueryRow(ctx, query, itemID).Scan(&stock); err != nil {
		return false, fmt.Errorf("selecting stock: %w", err)
	}
	lockWait := time.Since(lockStart)

	if forUpdate {
		fmt.Printf("  %s: lock acquired (waited %.1f ms), stock=%d\n", label, float64(lockWait.Microseconds())/1000, stock)
		time.Sleep(lockHold) // simulate work done while holding the lock
	} else {
		fmt.Printf("  %s: read stock=%d, simulating slow processing...\n", label, stock)
		time.Sleep(naiveDelay) // forces both goroutines to read stock before either writes
	}

	if stock < qty {
		fmt.Printf("  %s: stock=%d < qty=%d -> insufficient, rollback\n", label, stock, qty)
		return false, nil
	}

	// Deliberately unguarded: no "AND stock >= qty", so a stale read passes here.
	if _, err := tx.Exec(ctx, "UPDATE items SET stock = stock - $1 WHERE id = $2", qty, itemID); err != nil {
		return false, fmt.Errorf("updating stock: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return false, fmt.Errorf("committing: %w", err)
	}

	fmt.Printf("  %s: stock=%d >= qty=%d -> purchased (stock -> %d)\n", label, stock, qty, stock-qty)
	return true, nil
}

func finalStock(ctx context.Context, pool *pgxpool.Pool, itemID int) (int, error) {
	var stock int
	err := pool.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1", itemID).Scan(&stock)
	return stock, err
}
