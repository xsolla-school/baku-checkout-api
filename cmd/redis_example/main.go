package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"checkout-api/internal/config"
	"github.com/redis/go-redis/v9"
)

type Config struct {
	RedisAddr string
}

func main() {
	_ = config.LoadEnvFile()

	cfg, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()

	client := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	defer client.Close()

	if err := client.Ping(ctx).Err(); err != nil {
		log.Fatalf("failed to connect to redis: %v", err)
	}

	const key = "profile:1"
	initialValue := `{"name":"Safiyar","role":"student"}`
	updatedValue := `{"name":"Safiyar","role":"backend"}`

	if err := client.Set(ctx, key, initialValue, 10*time.Minute).Err(); err != nil {
		log.Fatalf("insert failed: %v", err)
	}
	fmt.Printf("inserted %s = %s\n", key, initialValue)

	value, err := client.Get(ctx, key).Result()
	if err != nil {
		log.Fatalf("get failed: %v", err)
	}
	fmt.Printf("retrieved %s = %s\n", key, value)

	if err := client.Set(ctx, key, updatedValue, 10*time.Minute).Err(); err != nil {
		log.Fatalf("update failed: %v", err)
	}
	fmt.Printf("updated %s = %s\n", key, updatedValue)

	value, err = client.Get(ctx, key).Result()
	if err != nil {
		log.Fatalf("get after update failed: %v", err)
	}
	fmt.Printf("retrieved after update %s = %s\n", key, value)

	deleted, err := client.Del(ctx, key).Result()
	if err != nil {
		log.Fatalf("delete failed: %v", err)
	}
	fmt.Printf("deleted keys count = %d\n", deleted)

	_, err = client.Get(ctx, key).Result()
	if err == redis.Nil {
		fmt.Printf("%s no longer exists\n", key)
		return
	}
	if err != nil {
		log.Fatalf("final get failed: %v", err)
	}
}

func loadConfig() (*Config, error) {
	redisAddr, err := requireEnv("REDIS_ADDR")
	if err != nil {
		return nil, err
	}

	return &Config{
		RedisAddr: redisAddr,
	}, nil
}

func requireEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}

	return value, nil
}
