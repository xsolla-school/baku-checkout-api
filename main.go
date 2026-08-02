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
	http.HandleFunc("/user/order", handler.PlaceOrder)
	http.HandleFunc("/user/cart", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodGet:
			handler.GetUserCart(writer, request)
		case http.MethodPost:
			handler.CreateUserCartAndAddItems(writer, request)
		default:
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		}

	})
	http.HandleFunc("/user/cart/items/", func(writer http.ResponseWriter, request *http.Request) {
		switch request.Method {
		case http.MethodPatch:
			handler.UpdateQuantityOfCartItem(writer, request)
		case http.MethodDelete:
			handler.RemoveItemFromCart(writer, request)
		default:
			http.Error(writer, "method not allowed", http.StatusMethodNotAllowed)
		}
	})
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
	fmt.Printf("Payment failed after %d attempts\n", maxRetryCount)
}
