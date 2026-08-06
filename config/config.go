package config

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
)

const (
	defaultJWTTTL     = 15 * time.Minute
	defaultRefreshTTL = 7 * 24 * time.Hour
	minJWTSecretLen   = 32
)

type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   []byte
	JWTTTL      time.Duration
	RefreshTTL  time.Duration
}

func Load() (*Config, error) {
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("%w: failed to load .env file", err)
	}

	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, errors.New("DATABASE_URL is not set")
	}

	port := os.Getenv("PORT")
	if port == "" {
		return nil, errors.New("PORT is not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET is not set")
	}
	if len(jwtSecret) < minJWTSecretLen {
		return nil, fmt.Errorf("JWT_SECRET must be at least %d characters", minJWTSecretLen)
	}

	jwtTTL := defaultJWTTTL
	if raw := os.Getenv("JWT_TTL"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("JWT_TTL is invalid: %w", err)
		}
		if parsed <= 0 {
			return nil, errors.New("JWT_TTL must be positive")
		}
		jwtTTL = parsed
	}

	refreshTTL := defaultRefreshTTL
	if raw := os.Getenv("REFRESH_TTL"); raw != "" {
		parsed, err := time.ParseDuration(raw)
		if err != nil {
			return nil, fmt.Errorf("REFRESH_TTL is invalid: %w", err)
		}
		if parsed <= 0 {
			return nil, errors.New("REFRESH_TTL must be positive")
		}
		refreshTTL = parsed
	}

	config := &Config{
		DatabaseURL: databaseURL,
		Port:        port,
		JWTSecret:   []byte(jwtSecret),
		JWTTTL:      jwtTTL,
		RefreshTTL:  refreshTTL,
	}

	return config, nil
}
