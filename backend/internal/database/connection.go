package database

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strings"

	"school-management-system/internal/config"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Connect opens the ordinary runtime database pool.
func Connect(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	return ConnectAs(ctx, cfg, cfg.DBUser, cfg.DBPassword)
}

// ConnectAs opens a pool against the validated common database endpoint using
// an explicitly supplied identity. It deliberately has no credential fallback.
func ConnectAs(ctx context.Context, cfg config.Config, username, password string) (*pgxpool.Pool, error) {
	if err := cfg.ValidateDatabase(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(username) == "" || strings.TrimSpace(password) == "" {
		return nil, fmt.Errorf("database connection identity is incomplete")
	}

	u := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(username, password),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   "/" + cfg.DBName,
	}

	query := u.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	u.RawQuery = query.Encode()

	pool, err := pgxpool.New(ctx, u.String())
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	return pool, nil
}
