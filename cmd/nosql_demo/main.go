package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	ctx := context.Background()

	// 1. Connect to Redis
	client := redis.NewClient(&redis.Options{
		Addr: "localhost:6379", // Default Redis port
	})
	defer client.Close()

	// Ping to verify connection
	if err := client.Ping(ctx).Err(); err != nil {
		panic(fmt.Sprintf("failed to connect to redis: %v", err))
	}
	fmt.Println("Connected to Redis!")

	// CREATE (Insert)
	//here, we set user_1 with active and a 1hour expiration.
	err := client.Set(ctx, "session:user_1", "active", 1*time.Hour).Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("Inserted session data.")

	// READ (Retrieve)
	val, err := client.Get(ctx, "session:user_1").Result()
	if err != nil {
		panic(err)
	}
	fmt.Printf("Retrieved session: %s\n", val)

	// UPDATE
	err = client.Set(ctx, "session:user_1", "inactive", 1*time.Hour).Err()
	if err != nil {
		panic(err)
	}

	updatedVal, _ := client.Get(ctx, "session:user_1").Result()
	fmt.Printf("Updated session to: %s\n", updatedVal)

	// DELETE
	err = client.Del(ctx, "session:user_1").Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("Deleted session data.")

	//verify it's gone
	_, err = client.Get(ctx, "session:user_1").Result()
	if err == redis.Nil {
		fmt.Println("Confirmed: key no longer exists.")
	}
}

//use docker run -d -p 6379:6379 redis
