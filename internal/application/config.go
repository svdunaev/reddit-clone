package application

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Level           slog.Level
	HTTPAddr        string
	DB_HOST         string
	DB_PORT         string
	DB_NAME         string
	DB_USER         string
	DB_PASSWORD     string
	DB_SSLMODE      string
	DB_MAXCONNS     int32
	DB_MINCONNS     int32
	DB_CONNLIFETIME time.Duration
}

func NewConfig() (*Config, error) {
	var level slog.Level

	rawLogLevel := os.Getenv("LOG_LEVEL")
	if err := level.UnmarshalText([]byte(rawLogLevel)); err != nil {
		level = slog.LevelInfo
	}

	httpAddr := os.Getenv("HTTP_ADDR")

	dbHost := os.Getenv("POSTGRES_HOST")
	dbPosrt := os.Getenv("POSTGRES_PORT")
	dbName := os.Getenv("POSTGRES_DB")
	dbUser := os.Getenv("POSTGRES_USER")
	dbPassword := os.Getenv("POSTGRES_PASSWORD")
	dbSSLMode := os.Getenv("POSTGRES_SSL")

	dbMaxConns, err := getEnvInt(os.Getenv("POSTGRES_MAXCONNS"), 25)
	if err != nil {
		log.Fatal("db max conns value is invalid")
	}

	dbMinConns, err := getEnvInt(os.Getenv("POSTGRES_MINCONNS"), 5)
	if err != nil {
		log.Fatal("db min conns value is invalid")
	}

	dbConnectionLifetime, err := getEnvDuration(os.Getenv("POSTGRES_MAXCONNLIFETIME_HOURS"), 1*time.Hour)
	if err != nil {
		log.Fatal("db connetion lifetime value is invalid")
	}

	return &Config{
		Level:           level,
		HTTPAddr:        httpAddr,
		DB_HOST:         dbHost,
		DB_PORT:         dbPosrt,
		DB_NAME:         dbName,
		DB_USER:         dbUser,
		DB_PASSWORD:     dbPassword,
		DB_SSLMODE:      dbSSLMode,
		DB_MAXCONNS:     dbMaxConns,
		DB_MINCONNS:     dbMinConns,
		DB_CONNLIFETIME: dbConnectionLifetime,
	}, nil
}

func getEnvInt(key string, fallback int32) (int32, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}

	parsed, err := strconv.ParseInt(v, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return int32(parsed), nil
}

func getEnvDuration(key string, fallback time.Duration) (time.Duration, error) {
	v := os.Getenv(key)
	if v == "" {
		return fallback, nil
	}

	parsed, err := time.ParseDuration(v)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}

	return parsed, nil
}
