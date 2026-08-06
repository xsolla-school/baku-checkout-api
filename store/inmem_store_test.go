package store

import (
	"checkout-api/models"
	"context"
	"sync"
	"testing"
)

func TestCreateOrder_RejectsInsufficientStock(t *testing.T) {
	s := NewInMemStore() // item 3 ("Keyboard") starts with Stock: 30

	_, err := s.CreateOrder(context.Background(), 1, []models.LineItem{
		{ItemID: 3, Quantity: 31, Price: 8000},
	}, 31*8000, "paid")
	if err == nil {
		t.Fatal("expected an error ordering more than available stock, got nil")
	}
}

// TestCreateOrder_ConcurrentOrdersCannotOversell simulates two goroutines
// racing to buy the last unit of an item. With the mutex in place, exactly
// one should succeed and one should fail with "insufficient stock" - stock
// should never go negative.
func TestCreateOrder_ConcurrentOrdersCannotOversell(t *testing.T) {
	s := NewInMemStore()
	s.items[1].Stock = 1 // exactly one Laptop left

	var wg sync.WaitGroup
	results := make(chan error, 2)

	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := s.CreateOrder(context.Background(), 1, []models.LineItem{
				{ItemID: 1, Quantity: 1, Price: 120000},
			}, 120000, "paid")
			results <- err
		}()
	}
	wg.Wait()
	close(results)

	successes, failures := 0, 0
	for err := range results {
		if err == nil {
			successes++
		} else {
			failures++
		}
	}

	if successes != 1 || failures != 1 {
		t.Fatalf("want exactly 1 success and 1 failure, got %d successes and %d failures", successes, failures)
	}
	if s.items[1].Stock != 0 {
		t.Fatalf("stock should be exactly 0 after the race, got %d", s.items[1].Stock)
	}
}
