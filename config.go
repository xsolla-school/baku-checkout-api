package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// Config holds all runtime configuration that used to be hardcoded.
type Config struct {
	DatabaseURL      string
	JWTSigningSecret string
	Port             string
}

// loadDotEnv reads KEY=VALUE lines from a .env file into the process
// environment. It never overwrites a variable that's already set, so real
// environment variables (e.g. injected by your deploy platform) always win
// over the file. Missing file is not an error — plain env vars still work.
func loadDotEnv(path string) error {
	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, val, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		key = strings.TrimSpace(key)
		val = strings.Trim(strings.TrimSpace(val), `"'`)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, val)
		}
	}
	return scanner.Err()
}

// loadConfig loads .env (if present) and reads required settings out of
// the environment. It fails loudly if a required secret is missing instead
// of silently falling back to an insecure default.
func loadConfig() (Config, error) {
	_ = loadDotEnv(".env")

	cfg := Config{
		DatabaseURL:      os.Getenv("DATABASE_URL"),
		JWTSigningSecret: os.Getenv("JWT_SIGNING_SECRET"),
		Port:             os.Getenv("PORT"),
	}

	if cfg.DatabaseURL == "" {
		return cfg, fmt.Errorf("missing required environment variable: DATABASE_URL")
	}
	if cfg.JWTSigningSecret == "" {
		return cfg, fmt.Errorf("missing required environment variable: JWT_SIGNING_SECRET")
	}
	if len(cfg.JWTSigningSecret) < 32 {
		return cfg, fmt.Errorf("JWT_SIGNING_SECRET is too short (%d chars) — use at least 32 random bytes, e.g. `openssl rand -hex 32`", len(cfg.JWTSigningSecret))
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}

	return cfg, nil
}
