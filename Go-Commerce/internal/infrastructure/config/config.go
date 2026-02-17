package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	AppName        string
	Env            string
	HTTP           HTTPConfig
	Postgres       PostgresConfig
	Redis          RedisConfig
	JWT            JWTConfig
	Payment        PaymentConfig
	Outbox         OutboxConfig
	MigrationsPath string
}

type HTTPConfig struct {
	Address         string
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	ShutdownTimeout time.Duration
}

type PostgresConfig struct {
	DSN string
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

type JWTConfig struct {
	Secret          string
	AccessTokenTTL  time.Duration
	RefreshTokenTTL time.Duration
}

type PaymentConfig struct {
	Mode string
}

type OutboxConfig struct {
	PollInterval time.Duration
	BatchSize    int
}

func Load() (*Config, error) {
	_ = godotenv.Load()
	cfg := &Config{
		AppName: getEnv("APP_NAME", "go-commerce"),
		Env:     getEnv("APP_ENV", "development"),
		HTTP: HTTPConfig{
			Address:         getEnv("HTTP_ADDR", ":8080"),
			ReadTimeout:     getDuration("HTTP_READ_TIMEOUT", 10*time.Second),
			WriteTimeout:    getDuration("HTTP_WRITE_TIMEOUT", 15*time.Second),
			ShutdownTimeout: getDuration("HTTP_SHUTDOWN_TIMEOUT", 15*time.Second),
		},
		Postgres: PostgresConfig{DSN: getEnv("POSTGRES_DSN", "postgres://postgres:postgres@localhost:5432/go_commerce?sslmode=disable")},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:          getEnv("JWT_SECRET", "change-me"),
			AccessTokenTTL:  getDuration("JWT_ACCESS_TTL", 15*time.Minute),
			RefreshTokenTTL: getDuration("JWT_REFRESH_TTL", 7*24*time.Hour),
		},
		Payment: PaymentConfig{Mode: getEnv("PAYMENT_MODE", "async")},
		Outbox: OutboxConfig{
			PollInterval: getDuration("OUTBOX_POLL_INTERVAL", 2*time.Second),
			BatchSize:    getInt("OUTBOX_BATCH_SIZE", 100),
		},
		MigrationsPath: getEnv("MIGRATIONS_PATH", "./migrations"),
	}
	if cfg.JWT.Secret == "" || cfg.JWT.Secret == "change-me" {
		return nil, fmt.Errorf("JWT_SECRET must be set for non-local environments")
	}
	if cfg.Payment.Mode != "sync" && cfg.Payment.Mode != "async" {
		return nil, fmt.Errorf("PAYMENT_MODE must be sync or async")
	}
	return cfg, nil
}

func getEnv(key, fallback string) string {
	if val, ok := os.LookupEnv(key); ok {
		return val
	}
	return fallback
}

func getInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	i, err := strconv.Atoi(v)
	if err != nil {
		return fallback
	}
	return i
}

func getDuration(key string, fallback time.Duration) time.Duration {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	d, err := time.ParseDuration(v)
	if err != nil {
		return fallback
	}
	return d
}
