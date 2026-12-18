// internal/config/settings.go
package logger

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Settings struct {
	PostgresDSN       string
	AccessTokenSecret string
	ServerPort        int
	RedisAddr         string
}

func LoadSettings() (Settings, error) {
	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		return Settings{}, fmt.Errorf("load .env: %w", err)
	}

	dsn := os.Getenv("POSTGRES_DSN")
	if dsn == "" {
		return Settings{}, fmt.Errorf("POSTGRES_DSN is required")
	}
	accessTokenSecret := os.Getenv("ACCESS_TOKEN_SECRET")
	if len(accessTokenSecret) < 32 {
		return Settings{}, fmt.Errorf("ACCESS_TOKEN_SECRET must be at least 32 bytes")
	}

	port := 8080
	if value := os.Getenv("PORT"); value != "" {
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 1 || parsed > 65535 {
			return Settings{}, fmt.Errorf("PORT must be a valid port number")
		}
		port = parsed
	}
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6379"
	}

	return Settings{
		PostgresDSN:       dsn,
		AccessTokenSecret: accessTokenSecret,
		ServerPort:        port,
		RedisAddr:         redisAddr,
	}, nil
}
