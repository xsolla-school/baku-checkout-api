package config

import (
	"errors"
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	Port          string
	DbURL         string
	JWTSecret     string
	RefreshSecret string
}

func LoadConfig() (*Config, error) {

	err := godotenv.Load(".env")

	if err != nil {
		log.Fatal("Error loading .env file")
	}

	port := os.Getenv("PORT")

	if port == "" {
		port = "8080"
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		return nil, errors.New("DATABASE_URL environment variable not set")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		return nil, errors.New("JWT_SECRET environment variable not set")
	}

	refreshSecret := os.Getenv("REFRESH_TOKEN_SECRET")
	if refreshSecret == "" {
		return nil, errors.New("REFRESH_SECRET environment variable not set")
	}

	cfg := &Config{
		Port:          port,
		DbURL:         dbURL,
		JWTSecret:     jwtSecret,
		RefreshSecret: refreshSecret,
	}

	return cfg, nil
}
