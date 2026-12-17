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

// ConnectTimetablePublisher opens the optional, separately authenticated
// timetable publication pool. An entirely absent credential pair leaves the
// publisher disabled; partial or invalid credentials fail closed. API startup
// calls this helper after validating the complete publisher credential and
// signing-key configuration. Deployment must provision and approve the
// dedicated role before supplying those credentials.
func ConnectTimetablePublisher(ctx context.Context, cfg config.Config) (*pgxpool.Pool, error) {
	if err := cfg.ValidateTimetablePublisherDatabase(); err != nil {
		return nil, err
	}
	if strings.TrimSpace(cfg.TimetablePublisherDBUser) == "" &&
		cfg.TimetablePublisherDBPassword == "" {
		return nil, nil
	}
	return connectAs(ctx, cfg, strings.TrimSpace(cfg.TimetablePublisherDBUser), cfg.TimetablePublisherDBPassword, cfg.TimetablePublisherDBMaxConns)
}

// ConnectAs opens a pool against the validated common database endpoint using
// an explicitly supplied identity. It deliberately has no credential fallback.
func ConnectAs(ctx context.Context, cfg config.Config, username, password string) (*pgxpool.Pool, error) {
	return connectAs(ctx, cfg, username, password, 0)
}

// connectAs applies an explicit pool limit when maxConns is positive. A zero
// value preserves pgxpool defaults for the ordinary runtime pool only.
func connectAs(ctx context.Context, cfg config.Config, username, password string, maxConns int32) (*pgxpool.Pool, error) {
	if err := cfg.ValidateDatabase(); err != nil {
		return nil, err
	}
	if err := validateDatabaseIdentity(username, password); err != nil {
		return nil, err
	}

	poolConfig, err := buildPoolConfig(cfg, username, password, maxConns)
	if err != nil {
		return nil, err
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("create database pool: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("connect to PostgreSQL: %w", err)
	}

	return pool, nil
}


 // buildPoolConfig validates a database identity and constructs its pool
 // configuration. A positive maxConns is an explicit ceiling; zero retains
 // pgxpool's defaults for the ordinary runtime pool.
func buildPoolConfig(cfg config.Config, username, password string, maxConns int32) (*pgxpool.Config, error) {
	if err := cfg.ValidateDatabase(); err != nil {
		return nil, err
	}
	if err := validateDatabaseIdentity(username, password); err != nil {
		return nil, err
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

	poolConfig, err := pgxpool.ParseConfig(u.String())
	if err != nil {
		return nil, fmt.Errorf("parse database pool configuration: %w", err)
	}
	if maxConns > 0 {
		poolConfig.MaxConns = maxConns
	}
	return poolConfig, nil
}

// validateDatabaseIdentity validates the login name without altering the
// password. PostgreSQL passwords are opaque bytes; whitespace is significant.
func validateDatabaseIdentity(username, password string) error {
	if strings.TrimSpace(username) == "" || password == "" {
		return fmt.Errorf("database connection identity is incomplete")
	}
	return nil
}
