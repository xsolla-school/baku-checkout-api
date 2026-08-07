package main

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	ctx := context.Background()
	dbPool, err := pgxpool.New(ctx, "postgresql://postgres:Abil125255@localhost:5432/postgres")
	if err != nil {
		panic(err)
	}

	var waitGroup sync.WaitGroup

	waitGroup.Add(2)

	for workerIndex := 1; workerIndex <= 2; workerIndex++ {
		go func(id int) {
			defer waitGroup.Done()

			transaction, err := dbPool.Begin(ctx)
			if err != nil {
				return
			}
			defer transaction.Rollback(ctx)

			// pessimistic Lock: FOR UPDATE locks row until transaction commits
			var currentStock int
			err = transaction.QueryRow(ctx, "SELECT stock FROM items WHERE id = 1 FOR UPDATE").Scan(&currentStock)
			if err != nil || currentStock <= 0 {
				fmt.Printf("Worker %d: Out of stock!\n", id)
				return
			}

			//simulating processing time
			time.Sleep(100 * time.Millisecond)

			_, err = transaction.Exec(ctx, "UPDATE items SET stock = stock - 1 WHERE id = 1")
			if err != nil {
				return
			}

			transaction.Commit(ctx)
			fmt.Printf("Worker %d: Successfully purchased item!\n", id)
		}(workerIndex)
	}

	waitGroup.Wait()
}
