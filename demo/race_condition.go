package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	itemID = 1
)

func main() {
	ctx := context.Background()

	conn, err := pgx.Connect(
		ctx,
		"postgresql://postgres:postgres@localhost:5432/postgres",
	)
	if err != nil {
		panic(err)
	}
	defer conn.Close(ctx)

	err = conn.Ping(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Println("successfully connected to db")

	resetStock(ctx, conn)

	fmt.Println("\n========== WITHOUT FOR UPDATE ==========")

	var wg sync.WaitGroup
	wg.Add(2)

	go buyWithoutLock(ctx, conn, 1, &wg)
	go buyWithoutLock(ctx, conn, 2, &wg)

	wg.Wait()

	printStock(ctx, conn)

	// Reset again for the second experiment
	resetStock(ctx, conn)

	fmt.Println("\n========== WITH FOR UPDATE ==========")

	wg.Add(2)

	go buyWithLock(ctx, conn, 1, &wg)
	go buyWithLock(ctx, conn, 2, &wg)

	wg.Wait()

	printStock(ctx, conn)
}

func resetStock(ctx context.Context, conn *pgx.Conn) {
	_, err := conn.Exec(
		ctx,
		"update items set stock = 1 where id=$1", itemID)

	if err != nil {
		panic(err)
	}
}

func printStock(ctx context.Context, conn *pgx.Conn) {
	var stock int

	err := conn.QueryRow(
		ctx,
		"select stock from items where id=$1",
		itemID).Scan(&stock)

	if err != nil {
		panic(err)
	}

	fmt.Println("FINAL STOCK:", stock)
}

func buyWithoutLock(
	ctx context.Context,
	conn *pgx.Conn,
	customerID int,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	var stock int

	err := conn.QueryRow(
		ctx,
		"select stock from items where id=$1",
		itemID).Scan(&stock)

	if err != nil {
		fmt.Println("customer", customerID, "failed:", err)
		return
	}

	fmt.Println("customer", customerID, "sees stock:", stock)

	time.Sleep(2 * time.Second)

	if stock <= 0 {
		fmt.Println("customer", customerID, "out of stock")
		return
	}

	_, err = conn.Exec(
		ctx,
		"update items set stock = stock - 1 where id=$1",
		itemID)

	if err != nil {
		fmt.Println("customer", customerID, "failed updating stock:", err)
		return
	}

	fmt.Println("customer", customerID, "successfully bought item")
}

func buyWithLock(
	ctx context.Context,
	conn *pgx.Conn,
	customerID int,
	wg *sync.WaitGroup,
) {
	defer wg.Done()

	tx, err := conn.Begin(ctx)
	if err != nil {
		fmt.Println("transaction error:", err)
		return
	}
	defer tx.Rollback(ctx)

	var stock int

	err = tx.QueryRow(
		ctx,
		"select stock from items where id=$1 for update",
		itemID).Scan(&stock)

	if err != nil {
		fmt.Println("customer", customerID, "failed:", err)
		return
	}

	fmt.Println("customer", customerID, "locked item, stock:", stock)

	time.Sleep(2 * time.Second)

	if stock <= 0 {
		fmt.Println("customer", customerID, "out of stock")
		return
	}

	_, err = tx.Exec(
		ctx,
		"update items set stock = stock - 1 where id=$1",
		itemID)

	if err != nil {
		fmt.Println("customer", customerID, "failed updating:", err)
		return
	}

	err = tx.Commit(ctx)
	if err != nil {
		fmt.Println("commit error:", err)
		return
	}

	fmt.Println("customer", customerID, "successfully bought item")
}
