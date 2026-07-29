package config

import (
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
)

const (
	EnvLocal = "local"
)

// ErrEmptyJWTSecret is returned when JWT_SECRET is required but empty.
var ErrEmptyJWTSecret = errors.New("JWT_SECRET must be set outside of local environment")

// Config holds application configuration loaded from environment variables.
type Config struct {
	AppEnv  string
	AppPort string

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string

	JWTSecret string
}

func Load() (*Config, error) {
	// Load .env file if it exists, otherwise fall back to environment variables or defaults
	_ = godotenv.Load()

	cfg := &Config{
		AppEnv:  getEnv("APP_ENV", EnvLocal),
		AppPort: getEnv("APP_PORT", "8080"),

		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "3306"),
		DBUser:     getEnv("DB_USER", "fleet_user"),
		DBPassword: getEnv("DB_PASSWORD", "fleet_pass"),
		DBName:     getEnv("DB_NAME", "imperial_fleet"),

		JWTSecret: getEnv("JWT_SECRET", ""),
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("config validation failed: %w", err)
	}

	return cfg, nil
}

func (c *Config) validate() error {
	if c.JWTSecret == "" {
		if c.AppEnv == EnvLocal {
			log.Println("WARNING: JWT_SECRET is empty, using insecure default for local dev")
			c.JWTSecret = "local_dev_only_insecure_secret"
			return nil
		}
		return ErrEmptyJWTSecret
	}
	return nil
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}
