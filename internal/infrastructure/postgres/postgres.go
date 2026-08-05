package postgres

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse dsn: %w", err)
	}
	cfg.MaxConns = int32(envInt("POSTGRES_MAXCONNS", 10))
	cfg.MaxConnLifetime = time.Duration(envInt("POSTGRES_MAXCONNLIFETIME", 60)) * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}
	return pool, nil
}

func DSNFromEnv() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(envStr("POSTGRES_USER", "reddit"), envStr("POSTGRES_PASSWORD", "reddit")),
		Host:     envStr("POSTGRES_HOST", "localhost") + ":" + envStr("POSTGRES_PORT", "5432"),
		Path:     "/" + envStr("POSTGRES_DB", "reddit"),
		RawQuery: "sslmode=" + envStr("POSTGRES_SSLMODE", "disable"),
	}
	return u.String()
}

func envStr(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
func envInt(k string, d int) int {
	if v := os.Getenv(k); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return d
}
