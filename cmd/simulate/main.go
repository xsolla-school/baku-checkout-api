package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"

	"checkout-api/models"
	"checkout-api/store"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func main() {
	fmt.Println("Starting SAFE Race Condition Simulation...")

	if err := godotenv.Load(); err != nil {
		panic("Error loading .env file")
	}

	ctx := context.Background()
	dsn := fmt.Sprintf("host=localhost port=5432 user=%s password=%s dbname=postgres sslmode=disable",
		os.Getenv("POSTGRES_USERNAME"),
		os.Getenv("POSTGRES_PASSWORD"),
	)
	conn1, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer conn1.Close(ctx)

	conn2, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer conn2.Close(ctx)

	// Take the first available item from seed data (e.g., id = 1)
	itemID := 1
	var price int
	var name string
	err = conn1.QueryRow(ctx, "SELECT name, price FROM items WHERE id = $1", itemID).Scan(&name, &price)
	if err != nil {
		log.Fatalf("Item with ID %d not found! Make sure migrations and seed data are applied: %v", itemID, err)
	}

	orderQuantity := 120

	fmt.Printf("Using existing item '%s' (ID: %d). Two buyers will try to buy %d units each.\n", name, itemID, orderQuantity)
	fmt.Println("Two buyers are simultaneously trying to purchase this item using the SAFE CreateOrder method...")

	store1 := store.NewPostgresStore(conn1)
	store2 := store.NewPostgresStore(conn2)

	// Use WaitGroup and startGate to ensure both goroutines clash exactly at the same time
	var wg sync.WaitGroup
	wg.Add(2)
	startGate := make(chan struct{})

	// Simulate first buyer
	go func() {
		defer wg.Done()
		<-startGate
		items := []models.LineItem{{ItemID: itemID, Quantity: orderQuantity, Price: price}}
		_, err := store1.CreateOrder(ctx, 1, items, price, "paid")
		if err != nil {
			fmt.Printf("[Buyer 1] Purchase failed: %v\n", err)
		} else {
			fmt.Println("[Buyer 1] Purchase successful!")
		}
	}()

	// Simulate second buyer (starts simultaneously)
	go func() {
		defer wg.Done()
		<-startGate
		items := []models.LineItem{{ItemID: itemID, Quantity: orderQuantity, Price: price}}
		_, err := store2.CreateOrder(ctx, 2, items, price, "paid")
		if err != nil {
			fmt.Printf("[Buyer 2] Purchase failed: %v\n", err)
		} else {
			fmt.Println("[Buyer 2] Purchase successful!")
		}
	}()

	// Open the gate! Both goroutines execute their database logic concurrently.
	close(startGate)

	// Wait for both goroutines (buyers) to finish
	wg.Wait()

	// Check final stock
	var stock int
	err = conn1.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1", itemID).Scan(&stock)
	if err != nil {
		log.Fatalf("Failed to check stock: %v", err)
	}

	fmt.Printf("\nSimulation Results:\n")
	fmt.Printf("Final item stock: %d\n", stock)
	if stock >= 0 {
		fmt.Println("Success! Race condition prevented. Database stock did not drop below zero.")
	} else {
		fmt.Println("Failure! Stock is not 0, something went wrong.")
	}
}
