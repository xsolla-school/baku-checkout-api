package store

import (
	"context"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupTestDB(t *testing.T) *PostgresStore {
	t.Helper()

	connStr := "postgresql://postgres:ParlO78h**@localhost:5433/postgres"

	conn, err := pgxpool.New(context.Background(), connStr)
	if err != nil {
		t.Fatalf("Error while connecting: %v", err)
	}

	dbStore := NewPostgresStore(conn)

	return dbStore
}
func TestBuyItemWithLock_RaceCondition(t *testing.T) {
	// 1. DB bağlantısı qurulur
	dbStore := setupTestDB(t)
	itemID := 1
	_, err := dbStore.conn.Exec(context.Background(), "UPDATE items SET stock_size = 1 WHERE id = $1", itemID)
	if err != nil {
		t.Fatalf("Stok yenilənərkən xəta: %v", err)
	}

	var wg sync.WaitGroup
	successCount := 0
	var mu sync.Mutex

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, err := dbStore.BuyItemWithLock(context.Background(), itemID)
			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}
			if ok {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}()
	}

	wg.Wait()

	if successCount != 1 {
		t.Fatalf("Overselling bought: %d, expected: 1", successCount)
	}
}
