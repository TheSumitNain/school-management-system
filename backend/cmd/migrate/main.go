package main

import (
	"fmt"
	"log"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"school-management-system/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

var migrationRolePattern = regexp.MustCompile(`^[a-z_][a-z0-9_$]{0,62}$`)

// migrationDatabaseURL builds a DSN only for the migration process. The
// optional startup role is deliberately not part of the API/runtime DB config.
func migrationDatabaseURL(cfg config.Config, migrationRole string) (*url.URL, error) {
	if err := cfg.ValidateDatabase(); err != nil {
		return nil, err
	}

	migrationRole = strings.TrimSpace(migrationRole)
	if migrationRole != "" && !migrationRolePattern.MatchString(migrationRole) {
		return nil, fmt.Errorf("DB_MIGRATION_ROLE must be a lowercase PostgreSQL role identifier")
	}

	dbURL := &url.URL{
		Scheme: "postgres",
		User:   url.UserPassword(cfg.DBUser, cfg.DBPassword),
		Host:   net.JoinHostPort(cfg.DBHost, cfg.DBPort),
		Path:   "/" + cfg.DBName,
	}

	query := dbURL.Query()
	query.Set("sslmode", cfg.DBSSLMode)
	if migrationRole != "" {
		// lib/pq forwards PostgreSQL startup runtime parameters. golang-migrate
		// preserves this non-migrate query parameter for its database/sql DSN.
		query.Set("options", "-c role="+migrationRole)
	}
	dbURL.RawQuery = query.Encode()
	return dbURL, nil
}

func main() {
	cfg := config.Load()

	dbURL, err := migrationDatabaseURL(cfg, os.Getenv("DB_MIGRATION_ROLE"))
	if err != nil {
		log.Fatal(err)
	}

	migrationsPath, err := filepath.Abs("migrations")
	if err != nil {
		log.Fatal("Could not locate migrations directory")
	}

	migrationsPath = filepath.ToSlash(migrationsPath)

	sourceURL := "file:" + migrationsPath

	m, err := migrate.New(sourceURL, dbURL.String())
	if err != nil {
		log.Fatal("Could not initialize migrations: ", err)
	}
	defer func() {
		sourceErr, databaseErr := m.Close()
		if sourceErr != nil {
			log.Println("Migration source close error:", sourceErr)
		}
		if databaseErr != nil {
			log.Println("Migration database close error:", databaseErr)
		}
	}()

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatal("Migration failed: ", err)
	}

	fmt.Fprintln(os.Stdout, "Database migrations completed successfully")
}
