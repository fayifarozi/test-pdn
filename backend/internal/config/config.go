package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	Env           string
	Port          int
	DatabaseURL   string
	ProvincesFile string
}

func env(key, def string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return def
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port, err := strconv.Atoi(env("APP_PORT", "3000"))
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("APP_PORT tidak valid")
	}

	dsn := url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(env("POSTGRES_USER", "postgres"), os.Getenv("POSTGRES_PASSWORD")),
		Host:   net.JoinHostPort(env("POSTGRES_HOST", "localhost"), env("POSTGRES_PORT", "5432")),
		Path:   env("POSTGRES_DB", "testing"),
	}

	return &Config{
		Env:           env("NODE_ENV", "development"),
		Port:          port,
		DatabaseURL:   env("DATABASE_URL", dsn.String()),
		ProvincesFile: env("PROVINCES_FILE", "./provinces.json"),
	}, nil
}
