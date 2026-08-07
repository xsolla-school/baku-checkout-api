package store
import (
	"database/sql"
	"os"
	"sync"
	"testing"
	"time"

	_ "github.com/lib/pq"
)

func testStore(t *testing.T) *Store {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		url = "postgresql://checkout:checkout@localhost:5432/checkout?sslmode=disable"
	}
	conn, err := sql.Open("postgres", url)
	if err != nil {
		t.Fatalf("failed to connect: %v", err)
	}
	return NewStore(conn)
}

// TestDecrementStockUnsafe_Race demonstrates overselling: two goroutines race
// to buy the last unit of stock using the unprotected read-then-write method.
func TestDecrementStockUnsafe_Race(t *testing.T) {
	s := testStore(t)
	s.db.Exec(`UPDATE items SET stock_size = 1 WHERE id = 3`)

	var ready sync.WaitGroup
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]error, 2)

	for i := 0; i < 2; i++ {
		ready.Add(1)
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ready.Done()
			<-start
			t.Logf("goroutine %d starting at %s", idx, time.Now().Format("15:04:05.000000"))
			results[idx] = s.DecrementStockUnsafe(3, 1)
			t.Logf("goroutine %d finished at %s, err=%v", idx, time.Now().Format("15:04:05.000000"), results[idx])
		}(i)
	}

	ready.Wait()
	close(start)
	wg.Wait()

	successCount := 0
	for _, err := range results {
		if err == nil {
			successCount++
		}
	}

	var finalStock int
	s.db.QueryRow(`SELECT stock_size FROM items WHERE id = 3`).Scan(&finalStock)

	t.Logf("UNSAFE: successes=%d, final stock=%d (started at 1)", successCount, finalStock)
}

// TestDecrementStockSafe_Race repeats the same scenario using SELECT ... FOR
// UPDATE — only one goroutine should succeed.
func TestDecrementStockSafe_Race(t *testing.T) {
	s := testStore(t)
	s.db.Exec(`UPDATE items SET stock_size = 1 WHERE id = 3`)

	var ready sync.WaitGroup
	start := make(chan struct{})
	var wg sync.WaitGroup
	results := make([]error, 2)

	for i := 0; i < 2; i++ {
		ready.Add(1)
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			ready.Done()
			<-start
			t.Logf("goroutine %d starting at %s", idx, time.Now().Format("15:04:05.000000"))
			results[idx] = s.DecrementStockSafe(3, 1)
			t.Logf("goroutine %d finished at %s, err=%v", idx, time.Now().Format("15:04:05.000000"), results[idx])
		}(i)
	}

	ready.Wait()
	close(start)
	wg.Wait()

	successCount := 0
	for _, err := range results {
		if err == nil {
			successCount++
		}
	}

	var finalStock int
	s.db.QueryRow(`SELECT stock_size FROM items WHERE id = 3`).Scan(&finalStock)

	t.Logf("SAFE: successes=%d, final stock=%d (started at 1)", successCount, finalStock)
	if successCount != 1 {
		t.Errorf("expected exactly 1 success, got %d — locking did not work as expected", successCount)
	}
}