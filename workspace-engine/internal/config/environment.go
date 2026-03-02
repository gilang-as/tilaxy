package config

import (
	"log"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Environments struct {
	AppPort          string
	ReadPostgresDSN  string
	WritePostgresDSN string
	ShutdownTimeout  time.Duration
}

// LoadEnvironments load env from .env file and system
func LoadEnvironments() (Environments, error) {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found, using system environment")
	}

	shutdownTimeout := 30 * time.Second
	if timeoutStr := GetENV("SHUTDOWN_TIMEOUT_SECONDS"); timeoutStr != "" {
		if seconds, err := strconv.Atoi(timeoutStr); err == nil {
			shutdownTimeout = time.Duration(seconds) * time.Second
		}
	}

	envs := Environments{
		AppPort:          GetENV("APP_PORT", "8080"),
		ReadPostgresDSN:  GetENV("POSTGRES_DSN_READ", "postgres://read:postgres@localhost:5432/workspace_engine?sslmode=disable"),
		WritePostgresDSN: GetENV("POSTGRES_DSN_WRITE", "postgres://write:postgres@localhost:5432/workspace_engine?sslmode=disable"),
		ShutdownTimeout:  shutdownTimeout,
	}

	return envs, nil
}

// GetENV get environment variable or fallback to default value
func GetENV(key string, defaultValue ...string) string {
	value, exists := os.LookupEnv(key)
	if exists && value != "" {
		return value
	}

	if len(defaultValue) > 0 {
		return defaultValue[0]
	}

	return ""
}
