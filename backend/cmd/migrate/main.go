package main

import (
	"flag"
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
	steps := flag.Int("steps", 0, "apply at most this many migrations; zero applies all pending migrations")
	recoverV169Dirty := flag.Bool("recover-v169-dirty", false, "reset only the verified local V169 dirty marker to version 168")
	flag.Parse()
	if *steps < 0 {
		log.Fatal("-steps must be zero or a positive integer")
	}
	if *recoverV169Dirty && *steps != 0 {
		log.Fatal("-recover-v169-dirty cannot be combined with -steps")
	}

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
	// Keep Windows drive paths opaque (file:D:/...) so golang-migrate's file
	// source restores the drive path before filepath.Abs handles it.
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

	if *recoverV169Dirty {
		host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
		if cfg.DBName != "school_management" ||
			(cfg.DBPort != "5432") ||
			(host != "127.0.0.1" && host != "localhost" && host != "::1") {
			log.Fatal("-recover-v169-dirty is restricted to local school_management on port 5432")
		}
		if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
			log.Fatal("-recover-v169-dirty requires DB_MIGRATION_ROLE=school_owner")
		}
		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			log.Fatal("Could not inspect migration state: ", versionErr)
		}
		if version != 169 || !dirty {
			log.Fatalf("V169 recovery refused: expected version=169 dirty=true, found version=%d dirty=%t", version, dirty)
		}
		if forceErr := m.Force(168); forceErr != nil {
			log.Fatal("Could not reset verified V169 dirty marker to version 168: ", forceErr)
		}
		fmt.Fprintln(os.Stdout, "Verified local V169 dirty marker reset to version 168; no migration SQL was executed")
		return
	}

	if *steps > 0 {
		err = m.Steps(*steps)
	} else {
		err = m.Up()
	}
	if err != nil && err != migrate.ErrNoChange {
		log.Fatal("Migration failed: ", err)
	}

	fmt.Fprintln(os.Stdout, "Database migrations completed successfully")
}
