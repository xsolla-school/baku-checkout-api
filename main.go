package main

import (
	"checkout-api/handlers"
	"checkout-api/store"
	"errors"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"time"
)

func main() {
	itemStore := store.NewStore()
	handler := handlers.NewHandler(itemStore)
	http.HandleFunc("/items", handler.GetItems)
	http.HandleFunc("/items/", handler.GetItemById)
	http.HandleFunc("/orders", handler.CreateOrder)
	http.HandleFunc("/users/", handler.GetUserOrders)
	ProcessPayment(23407, 3)
	log.Fatal(http.ListenAndServe(":8080", nil))

}

func MockPayment(amountInCents int) error {
	amountInDollars := float64(amountInCents) / 100
	if rand.Int()%2 == 1 {
		fmt.Printf("Payment of $%.2f succeeded\n", amountInDollars)
		return nil
	}
	return errors.New(fmt.Sprintf("Payment of $%.2f failed\n", amountInDollars))
}

func ProcessPayment(amount int, maxRetryCount int) {
	backoff := 500 * time.Millisecond
	for attempt := 1; attempt <= maxRetryCount; attempt++ {
		if err := MockPayment(amount); err != nil {
			fmt.Println("Payment of failed")
			time.Sleep(backoff)
			backoff = backoff * 2
			continue
		}
		return
	}
	fmt.Printf("payment failed after %d attempts\n", maxRetryCount)
}
