package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type ServerConfig struct {
	DatabaseURL      string
	JWTSigningSecret string
}

func LoadEnvFile() error {
	return godotenv.Load(".env")
}

func LoadServerConfig() (*ServerConfig, error) {
	databaseURL, err := RequireEnv("DATABASE_URL")
	if err != nil {
		return nil, err
	}

	jwtSigningSecret, err := RequireEnv("JWT_SIGNING_SECRET")
	if err != nil {
		return nil, err
	}

	return &ServerConfig{
		DatabaseURL:      databaseURL,
		JWTSigningSecret: jwtSigningSecret,
	}, nil
}

func RequireEnv(key string) (string, error) {
	value, ok := os.LookupEnv(key)
	value = strings.TrimSpace(value)
	if !ok || value == "" {
		return "", fmt.Errorf("%s is required", key)
	}

	return value, nil
}
