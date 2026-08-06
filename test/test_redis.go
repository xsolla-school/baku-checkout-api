package main

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func main() {
	// 1. Connect to Redis (Running on your local Docker instance)
	ctx := context.Background()
	client := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "", // No password by default for local Docker Redis
		DB:       0,  // Default DB
	})

	fmt.Println("Connected to Redis!")
	key := "user:1:cart_status"

	// 2. CREATE (Insert Data)
	// We set a value with a 10-minute TTL (Time To Live)
	err := client.Set(ctx, key, "active", 10*time.Minute).Err()
	if err != nil {
		panic(err)
	}
	fmt.Println("✅ CREATE: Successfully inserted cart status.")

	// 3. READ (Retrieve Data)
	val, err := client.Get(ctx, key).Result()
	if err != nil {
		panic(err)
	}
	fmt.Printf("✅ READ: Retrieved value -> %s\n", val)

	// 4. UPDATE (Update Data)
	// Redis doesn't have a strict "update" command; you just overwrite the key
	err = client.Set(ctx, key, "checked_out", 10*time.Minute).Err()
	if err != nil {
		panic(err)
	}

	newVal, _ := client.Get(ctx, key).Result()
	fmt.Printf("✅ UPDATE: New value is -> %s\n", newVal)

	// 5. DELETE (Remove Data)
	err = client.Del(ctx, key).Err()
	if err != nil {
		panic(err)
	}

	// Verify it was completely deleted
	_, err = client.Get(ctx, key).Result()
	if err == redis.Nil {
		fmt.Println("✅ DELETE: Key was successfully removed from Redis.")
	}
}
