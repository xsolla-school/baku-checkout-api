package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBUrl     string
	JWTSecret []byte
}

func LoadConfig() *Config {
	if err := godotenv.Load(); err != nil {
		log.Fatal("Error loading .env file")
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("Error loading JWT secret")
	}

	return &Config{
		DBUrl:     os.Getenv("DB_URL"),
		JWTSecret: []byte(jwtSecret),
	}
}
