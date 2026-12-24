package main

import (
	"database/sql"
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
	_ "github.com/lib/pq"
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
	recoverV181Dirty := flag.Bool("recover-v181-dirty", false, "reset only the verified local V181 dirty marker to version 180 when V181 changes are absent")
	diagnoseMigrationState := flag.Bool("diagnose-migration-state", false, "compare golang-migrate state with the migration connection state without modifying the database")
	flag.Parse()
	if *steps < 0 {
		log.Fatal("-steps must be zero or a positive integer")
	}
	if (*recoverV169Dirty || *recoverV181Dirty) && *steps != 0 {
		log.Fatal("dirty recovery flags cannot be combined with -steps")
	}
	if *recoverV169Dirty && *recoverV181Dirty {
		log.Fatal("only one dirty recovery flag may be used at a time")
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

	if *diagnoseMigrationState {
		db, openErr := sql.Open("postgres", dbURL.String())
		if openErr != nil {
			log.Fatal("Could not open migration diagnostic connection: ", openErr)
		}
		defer db.Close()

		var databaseName, currentUser, sessionUser, serverAddress, schemaName, searchPath, activeRole string
		var tableVersion int64
		var tableDirty bool
		queryErr := db.QueryRow(`
			SELECT current_database(), current_user, session_user,
			       COALESCE(inet_server_addr()::text, 'local-socket'),
			       current_schema(), current_setting('search_path'),
			       current_setting('role'),
			       version, dirty
			  FROM public.schema_migrations
		`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &schemaName, &searchPath, &activeRole, &tableVersion, &tableDirty)
		if queryErr != nil {
			log.Fatal("Could not query migration diagnostic state: ", queryErr)
		}

		migrateVersion, migrateDirty, migrateErr := m.Version()
		fmt.Fprintf(os.Stdout, "Migration connection: database=%s current_user=%s session_user=%s server=%s schema=%s search_path=%s role=%s\n",
			databaseName, currentUser, sessionUser, serverAddress, schemaName, searchPath, activeRole)
		fmt.Fprintf(os.Stdout, "public.schema_migrations: version=%d dirty=%t\n", tableVersion, tableDirty)
		if migrateErr != nil {
			fmt.Fprintf(os.Stdout, "golang-migrate Version(): error=%v\n", migrateErr)
		} else {
			fmt.Fprintf(os.Stdout, "golang-migrate Version(): version=%d dirty=%t\n", migrateVersion, migrateDirty)
		}
		return
	}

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

	if *recoverV181Dirty {
		host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
		if cfg.DBName != "school_management" || cfg.DBPort != "5432" || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
			log.Fatal("-recover-v181-dirty is restricted to local school_management on port 5432")
		}
		if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
			log.Fatal("-recover-v181-dirty requires DB_MIGRATION_ROLE=school_owner")
		}
		// Compare the migration driver's view with a direct SQL read in the
		// same process before any recovery decision. This is diagnostic only:
		// a mismatch always refuses recovery and never changes the marker.
		verifyDB, openErr := sql.Open("postgres", dbURL.String())
		if openErr != nil {
			log.Fatal("Could not open V181 recovery verification connection: ", openErr)
		}
		defer verifyDB.Close()

		var databaseName, currentUser, sessionUser, serverAddress, schemaName, searchPath string
		var directVersion int64
		var directDirty bool
		directErr := verifyDB.QueryRow("SELECT current_database(), current_user, session_user, COALESCE(inet_server_addr()::text, 'local-socket'), current_schema(), current_setting('search_path'), version, dirty FROM public.schema_migrations").Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &schemaName, &searchPath, &directVersion, &directDirty)
		if directErr != nil {
			log.Fatal("Could not read direct V181 recovery state: ", directErr)
		}

		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			log.Fatal("Could not inspect migration state: ", versionErr)
		}
		fmt.Fprintf(os.Stdout, "V181 recovery state: database=%s current_user=%s session_user=%s server=%s schema=%s search_path=%s direct_sql=%d/%t golang_migrate=%d/%t\\n", databaseName, currentUser, sessionUser, serverAddress, schemaName, searchPath, directVersion, directDirty, version, dirty)
		if directVersion != version || directDirty != dirty {
			log.Fatal("V181 recovery refused: direct SQL and golang-migrate report different states; no changes made")
		}
		if version != 181 || !dirty {
			log.Fatalf("V181 recovery refused: expected version=181 dirty=true, found version=%d dirty=%t", version, dirty)
		}
		if openErr != nil {
			log.Fatal("Could not open V181 recovery verification connection: ", openErr)
		}
		defer verifyDB.Close()
		var safe bool
		verifyErr := verifyDB.QueryRow(`
			SELECT current_database()='school_management' AND current_user='school_owner' AND to_regprocedure('public.draft_superseded_timetable_version()') IS NULL AND NOT EXISTS (SELECT 1 FROM pg_catalog.pg_trigger WHERE tgname='trg_draft_superseded_timetable_version' AND NOT tgisinternal) AND position('superseding_event' IN pg_catalog.pg_get_functiondef('public.guard_v117_published_timetable_content()'::regprocedure))=0 AND position('withdrawal.effective_school_date=GREATEST' IN pg_catalog.pg_get_functiondef('public.guard_v117_published_timetable_content()'::regprocedure))=0 AND position('p_effective_school_date<>GREATEST' IN pg_catalog.pg_get_functiondef('public.consume_timetable_publication_withdrawal_assertion(text,bytea,bytea,timestamp with time zone,bytea,bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure))=0
		`).Scan(&safe)
		if verifyErr != nil {
			log.Fatal("Could not verify V181 rollback state: ", verifyErr)
		}
		if !safe {
			log.Fatal("V181 recovery refused: database does not match the verified pre-V181 catalog state")
		}
		if forceErr := m.Force(180); forceErr != nil {
			log.Fatal("Could not reset verified V181 dirty marker to version 180: ", forceErr)
		}
		fmt.Fprintln(os.Stdout, "Verified local V181 changes are absent; dirty marker reset to version 180. No migration SQL was executed.")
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
