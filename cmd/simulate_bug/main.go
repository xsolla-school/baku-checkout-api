package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/joho/godotenv"
)

func BuggyCreateOrder(ctx context.Context, conn *pgx.Conn, itemID int, quantity int) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// NAIVE APPROACH: read stock without any lock (NO 'FOR UPDATE')
	var stock int
	err = tx.QueryRow(ctx, "SELECT stock FROM items WHERE id = $1", itemID).Scan(&stock)
	if err != nil {
		return err
	}

	if stock < quantity {
		return fmt.Errorf("insufficient stock")
	}

	// Add a tiny pause to simulate long-running logic (like payment processing or heavy calculations)
	// which easily allows the other goroutine to read stock=1 before we update it.
	time.Sleep(50 * time.Millisecond)

	// Deduct stock (if both goroutines read sufficient stock, both will reach here!)
	_, err = tx.Exec(ctx, "UPDATE items SET stock = stock - $1 WHERE id = $2", quantity, itemID)
	if err != nil {
		return err
	}

	// Save order
	_, err = tx.Exec(ctx, "INSERT INTO orders (user_id, total, status) VALUES (1, 100, 'paid')")
	if err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func main() {
	fmt.Println("Starting BUGGY Race Condition Simulation...")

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

	// Take the first available item from seed data
	itemID := 1
	var name string
	err = conn1.QueryRow(ctx, "SELECT name FROM items WHERE id = $1", itemID).Scan(&name)
	if err != nil {
		log.Fatalf("Item with ID %d not found! %v", itemID, err)
	}

	orderQuantity := 120

	fmt.Printf("Using existing item '%s' (ID: %d). Two buyers will try to buy %d units each.\n", name, itemID, orderQuantity)
	fmt.Println("Two buyers are simultaneously trying to purchase this item using the BUGGY method...")

	// Use WaitGroup and startGate to ensure both goroutines clash exactly at the same time
	var wg sync.WaitGroup
	wg.Add(2)
	startGate := make(chan struct{})

	// Simulate first buyer
	go func() {
		defer wg.Done()
		<-startGate // wait for the start signal
		err := BuggyCreateOrder(ctx, conn1, itemID, orderQuantity)
		if err != nil {
			fmt.Printf("[Buyer 1] Purchase failed: %v\n", err)
		} else {
			fmt.Println("[Buyer 1] Purchase successful!")
		}
	}()

	// Simulate second buyer
	go func() {
		defer wg.Done()
		<-startGate // wait for the start signal
		err := BuggyCreateOrder(ctx, conn2, itemID, orderQuantity)
		if err != nil {
			fmt.Printf("[Buyer 2] Purchase failed: %v\n", err)
		} else {
			fmt.Println("[Buyer 2] Purchase successful!")
		}
	}()

	// Open the gate! Both goroutines start working concurrently!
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
	if stock < 0 {
		fmt.Println("Disaster! Race condition occurred. Database stock dropped below zero (Overselling)!")
	} else if stock == 0 {
		fmt.Println("Luck! The bug didn't manifest this exact time. Run it again.")
	}
}
