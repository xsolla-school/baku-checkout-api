package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

func main() { // task 4 test, This script sends two concurrent goroutines (simulating two different users clicking "Buy" at the exact same millisecond).
	var wg sync.WaitGroup
	url := "http://localhost:8080/orders"

	fmt.Println("Simulating Race Condition: 2 users trying to buy the LAST laptop...")

	// Send 2 concurrent requests
	for i := 1; i <= 2; i++ {
		wg.Add(1)
		go func(userID int) {
			defer wg.Done()

			// Both users want item_id 1 (The Laptop)
			reqBody := fmt.Sprintf(`{"user_id": %d, "items": [{"item_id": 1, "quantity": 1}]}`, userID)
			req, _ := http.NewRequest("POST", url, strings.NewReader(reqBody))
			req.Header.Set("Content-Type", "application/json")

			// Injecting UnixNano guarantees the keys are 100% unique, forcing them to the database
			uniqueKey := fmt.Sprintf("db-race-%d-%d", userID, time.Now().UnixNano())
			req.Header.Set("Idempotency-Key", uniqueKey)

			client := &http.Client{}
			resp, err := client.Do(req)
			if err != nil {
				fmt.Printf("User %d Request failed: %v\n", userID, err)
				return
			}
			defer resp.Body.Close()

			body, _ := io.ReadAll(resp.Body)
			fmt.Printf("User %d Result: [%s] %s\n", userID, resp.Status, string(body))
		}(i)
	}

	wg.Wait()
	fmt.Println("Test complete.")
}
