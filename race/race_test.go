package race // ← ayrı package

import (
	"context"
	"fmt"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5"
)

func TestRaceCondition_WithLock(t *testing.T) {

	runTest(t, true)
}

func TestRaceCondition_WithoutLock(t *testing.T) {

	runTest(t, false)
}

func runTest(t *testing.T, useLock bool) {
	ctx := context.Background()
	connStr := "postgresql://postgres:12345@localhost:5432/Checkout_Api"
	itemID := 1
	quantity := 1

	var wg sync.WaitGroup
	results := make([]string, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()

			conn, err := pgx.Connect(ctx, connStr)
			if err != nil {
				t.Errorf("goroutine %d: connect error: %v", id, err)
				return
			}
			defer conn.Close(ctx)

			tx, _ := conn.Begin(ctx)
			defer tx.Rollback(ctx)

			query := "SELECT stock FROM items WHERE id = $1"
			if useLock {
				query += " FOR UPDATE" // kilid
			}

			var stock int
			tx.QueryRow(ctx, query, itemID).Scan(&stock)

			if stock < quantity {
				results[id] = fmt.Sprintf("goroutine %d: ❌ NOT enough stock (%d)", id, stock)
				return
			}

			tx.Exec(ctx,
				"UPDATE items SET stock = stock - $1 WHERE id = $2",
				quantity, itemID,
			)

			tx.Commit(ctx)
			results[id] = fmt.Sprintf("goroutine %d: ✅ SUCCESS (stock was %d)", id, stock)
		}(i)
	}

	wg.Wait()

	for _, r := range results {
		t.Log(r)
	}
}
