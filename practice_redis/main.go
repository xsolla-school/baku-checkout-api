package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

const (
	sessionKey = "session:abc123"
	sessionTTL = 15 * time.Minute
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	client, err := connect()
	if err != nil {
		return err
	}
	defer client.Close()

	ctx := context.Background()

	if err := createSession(ctx, client); err != nil {
		return err
	}
	if err := readSession(ctx, client); err != nil {
		return err
	}
	if err := updateSession(ctx, client); err != nil {
		return err
	}

	return deleteSession(ctx, client)
}

func connect() (*redis.Client, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("%w: failed to load .env file", err)
	}

	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		addr = "localhost:6379"
	}

	client := redis.NewClient(&redis.Options{Addr: addr})

	if err := client.Ping(context.Background()).Err(); err != nil {
		return nil, fmt.Errorf("%w: unable to reach redis at %s", err, addr)
	}

	return client, nil
}

func createSession(ctx context.Context, client *redis.Client) error {
	session := map[string]any{
		"user_id":    1,
		"ip":         "127.0.0.1",
		"created_at": time.Now().Format(time.RFC3339),
	}

	if err := client.HSet(ctx, sessionKey, session).Err(); err != nil {
		return fmt.Errorf("%w: failed to create session", err)
	}

	if err := client.Expire(ctx, sessionKey, sessionTTL).Err(); err != nil {
		return fmt.Errorf("%w: failed to set session ttl", err)
	}

	log.Println("insert:   session created")

	return nil
}

func readSession(ctx context.Context, client *redis.Client) error {
	session, err := client.HGetAll(ctx, sessionKey).Result()
	if err != nil {
		return fmt.Errorf("%w: failed to read session", err)
	}

	ttl, err := client.TTL(ctx, sessionKey).Result()
	if err != nil {
		return fmt.Errorf("%w: failed to read session ttl", err)
	}

	log.Printf("retrieve: %v, %s left", session, ttl.Round(time.Second))

	return nil
}

func updateSession(ctx context.Context, client *redis.Client) error {
	if err := client.HSet(ctx, sessionKey, "ip", "10.0.0.7").Err(); err != nil {
		return fmt.Errorf("%w: failed to update session", err)
	}

	session, err := client.HGetAll(ctx, sessionKey).Result()
	if err != nil {
		return fmt.Errorf("%w: failed to read updated session", err)
	}

	log.Printf("update:   %v", session)

	return nil
}

func deleteSession(ctx context.Context, client *redis.Client) error {
	if err := client.Del(ctx, sessionKey).Err(); err != nil {
		return fmt.Errorf("%w: failed to delete session", err)
	}

	log.Println("delete:   session removed")

	return nil
}
