package nosql

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

func RunRedisDemo() {
	ctx := context.Background()

	rdb := redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
	})
	defer rdb.Close()

	// INSERT
	err := rdb.Set(ctx, "user:1:session", "token-abc-123", 30*time.Minute).Err()
	if err != nil {
		fmt.Println("Set error:", err)
		return
	}
	fmt.Println("Inserted session token")

	// RETRIEVE
	val, err := rdb.Get(ctx, "user:1:session").Result()
	if err != nil {
		fmt.Println("Get error:", err)
		return
	}
	fmt.Println("Retrieved:", val)

	// UPDATE (same as Set with new value)
	rdb.Set(ctx, "user:1:session", "token-xyz-999", 30*time.Minute)
	fmt.Println("Updated session token")

	// DELETE
	rdb.Del(ctx, "user:1:session")
	fmt.Println("Deleted session token")
}
