package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"checkout-api/auth"
	"checkout-api/config"
	"checkout-api/handlers"
	"checkout-api/store"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	ctx := context.Background()

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("%w: unable to create connection pool", err)
	}
	defer pool.Close()

	if err := pool.Ping(ctx); err != nil {
		return fmt.Errorf("%w: unable to reach database", err)
	}

	itemStore := store.NewStore(pool)
	tokens := auth.NewIssuer(cfg.JWTSecret, cfg.JWTTTL, cfg.RefreshTTL)
	handler := handlers.NewHandler(itemStore, tokens)

	log.Printf("listening on :%s", cfg.Port)

	return http.ListenAndServe(":"+cfg.Port, handler.Routes())
}
