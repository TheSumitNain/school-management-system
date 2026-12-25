package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"school-management-system/internal/config"

	"github.com/golang-migrate/migrate/v4"
)

func migrationTestConfig() config.Config {
	return config.Config{
		AppEnv:     "test",
		DBHost:     "127.0.0.1",
		DBPort:     "5432",
		DBUser:     "school_migrator",
		DBName:     "school_runtime_lab",
		DBPassword: "test-password",
		DBSSLMode:  "disable",
	}
}

func TestMigrationDatabaseURLWithoutOwnerRole(t *testing.T) {
	cfg := migrationTestConfig()
	dbURL, err := migrationDatabaseURL(cfg, "")
	if err != nil {
		t.Fatalf("migrationDatabaseURL() error = %v", err)
	}
	if got := dbURL.Query().Get("sslmode"); got != cfg.DBSSLMode {
		t.Fatalf("sslmode = %q, want %q", got, cfg.DBSSLMode)
	}
	if got := dbURL.Query().Get("options"); got != "" {
		t.Fatalf("options = %q, want empty when migration role is unset", got)
	}
	if got := dbURL.User.Username(); got != cfg.DBUser {
		t.Fatalf("database user = %q, want %q", got, cfg.DBUser)
	}
}

func TestMigrationDatabaseURLSetsOnlyMigrationStartupRole(t *testing.T) {
	cfg := migrationTestConfig()
	dbURL, err := migrationDatabaseURL(cfg, "school_owner")
	if err != nil {
		t.Fatalf("migrationDatabaseURL() error = %v", err)
	}
	if got, want := dbURL.Query().Get("options"), "-c role=school_owner"; got != want {
		t.Fatalf("startup options = %q, want %q", got, want)
	}
	if got := dbURL.User.Username(); got != cfg.DBUser {
		t.Fatalf("login user = %q, want migrator login %q", got, cfg.DBUser)
	}
}

func TestMigrationDatabaseURLRejectsUnsafeRoleNames(t *testing.T) {
	cfg := migrationTestConfig()
	for _, role := range []string{
		"School_Owner",
		"owner role",
		"owner;DROP SCHEMA public",
		"owner' ",
		strings.Repeat("a", 64),
	} {
		t.Run(role, func(t *testing.T) {
			if _, err := migrationDatabaseURL(cfg, role); err == nil {
				t.Fatalf("migrationDatabaseURL() accepted unsafe role %q", role)
			}
		})
	}
}

func TestMigrationStartupRoleEndToEnd(t *testing.T) {
	if os.Getenv("RUN_MIGRATION_ROLE_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_MIGRATION_ROLE_INTEGRATION_TESTS=1 for an isolated PostgreSQL role test")
	}

	cfg := config.Load()
	role := os.Getenv("DB_MIGRATION_ROLE")
	if role == "" {
		t.Fatal("DB_MIGRATION_ROLE is required for the migration-role integration test")
	}
	dbURL, err := migrationDatabaseURL(cfg, role)
	if err != nil {
		t.Fatalf("build migration database URL: %v", err)
	}

	random := make([]byte, 6)
	if _, err := rand.Read(random); err != nil {
		t.Fatalf("generate isolated probe identifier: %v", err)
	}
	suffix := hex.EncodeToString(random)
	probeSchema := "migration_role_probe_" + suffix
	migrationsTable := "migration_role_versions_" + suffix

	migrationsDir := t.TempDir()
	schemaMigration := filepath.Join(migrationsDir, "000001_create_role_probe_schema.up.sql")
	if err := os.WriteFile(schemaMigration, []byte(fmt.Sprintf("CREATE SCHEMA %s;\n", probeSchema)), 0600); err != nil {
		t.Fatalf("write probe schema migration: %v", err)
	}
	tableMigration := filepath.Join(migrationsDir, "000002_create_role_probe_table.up.sql")
	if err := os.WriteFile(
		tableMigration,
		[]byte(fmt.Sprintf("CREATE TABLE %s.ownership_probe (id integer PRIMARY KEY);\n", probeSchema)),
		0600,
	); err != nil {
		t.Fatalf("write probe table migration: %v", err)
	}

	migrationURL := *dbURL
	query := migrationURL.Query()
	query.Set("x-migrations-table", migrationsTable)
	migrationURL.RawQuery = query.Encode()

	sourceURL := "file:" + filepath.ToSlash(migrationsDir)
	m, err := migrate.New(sourceURL, migrationURL.String())
	if err != nil {
		t.Fatalf("initialize golang-migrate with startup role: %v", err)
	}
	upErr := m.Up()
	sourceErr, databaseErr := m.Close()
	if upErr != nil {
		t.Fatalf("run probe migration as owner role: %v", upErr)
	}
	if sourceErr != nil {
		t.Errorf("close migration source: %v", sourceErr)
	}
	if databaseErr != nil {
		t.Errorf("close migration database: %v", databaseErr)
	}

	verificationURL := migrationURL
	verificationQuery := verificationURL.Query()
	verificationQuery.Del("x-migrations-table")
	verificationURL.RawQuery = verificationQuery.Encode()

	db, err := sql.Open("postgres", verificationURL.String())
	if err != nil {
		t.Fatalf("open verification connection: %v", err)
	}
	defer db.Close()
	defer func() {
		_, _ = db.Exec("DROP SCHEMA IF EXISTS " + probeSchema + " CASCADE")
		_, _ = db.Exec("DROP TABLE IF EXISTS public." + migrationsTable)
	}()

	var currentUser, sessionUser string
	if err := db.QueryRow("SELECT current_user, session_user").Scan(&currentUser, &sessionUser); err != nil {
		t.Fatalf("read PostgreSQL session identity: %v", err)
	}
	if currentUser != role {
		t.Errorf("current_user = %q, want migration owner role %q", currentUser, role)
	}
	if sessionUser != cfg.DBUser {
		t.Errorf("session_user = %q, want authenticated migrator %q", sessionUser, cfg.DBUser)
	}

	assertObjectOwner := func(schemaName, objectName string) {
		t.Helper()
		var owner string
		err := db.QueryRow(
			`SELECT pg_catalog.pg_get_userbyid(c.relowner)
			 FROM pg_catalog.pg_class c
			 JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
			 WHERE n.nspname = $1 AND c.relname = $2`,
			schemaName,
			objectName,
		).Scan(&owner)
		if err != nil {
			t.Errorf("read owner of %s.%s: %v", schemaName, objectName, err)
			return
		}
		if owner != role {
			t.Errorf("owner of %s.%s = %q, want %q", schemaName, objectName, owner, role)
		}
	}

	assertObjectOwner(probeSchema, "ownership_probe")
	assertObjectOwner("public", migrationsTable)

	var parsed *url.URL
	parsed, err = url.Parse(migrationURL.String())
	if err != nil {
		t.Fatalf("parse migration URL for assertion: %v", err)
	}
	if got := parsed.Query().Get("options"); got != "-c role="+role {
		t.Errorf("migration startup options = %q, want owner role", got)
	}
}



func TestV181ValidationUsesRollbackOnlyLocalTransaction(t *testing.T) {
	mainSource, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read migration command source: %v", err)
	}
	source := string(mainSource)
	for _, required := range []string{
		"func validateV181Transaction(",
		"cfg.DBName != \"school_management\"",
		"cfg.DBPort != \"5432\"",
		"DB_MIGRATION_ROLE=school_owner",
		"version != 180 || dirty",
		"tx.Exec(string(migrationSQL))",
		"SAVEPOINT v181_apply",
		"ROLLBACK TO SAVEPOINT v181_apply",
		"supersession diagnostics:",
		"extractV181PublishedGuardBlock(",
		"isolated rewrite succeeded:",
		"ROLLBACK TO SAVEPOINT v181_apply",
		"version_academic_year_id=publication_academic_year_id",
		"defer tx.Rollback()",
		"tx.Rollback()",
		"000181_timetable_superseded_version_draft.up.sql",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("V181 rollback-only validation is missing %q", required)
		}
	}
	if strings.Contains(source, "tx.Commit()") {
		t.Error("V181 validation must never commit its transaction")
	}
}

func TestV181PublishedGuardAddsIndependentSuccessorBranch(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	upPath := filepath.Join(migrationsDir, "000181_timetable_superseded_version_draft.up.sql")
	downPath := filepath.Join(migrationsDir, "000181_timetable_superseded_version_draft.down.sql")

	up, err := os.ReadFile(upPath)
	if err != nil {
		t.Fatalf("read V181 up migration: %v", err)
	}
	upSQL := string(up)
	for _, required := range []string{
		"v_updated := replace(",
		"IF OLD.status=''published'' THEN",
		"FROM public.timetable_publication_lifecycle_events superseding_event",
		"prior_publication.academic_year_id=OLD.academic_year_id",
		"scope_key",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("V181 up migration is missing scoped guard rewrite fragment %q", required)
		}
	}
	if !strings.Contains(upSQL, "'      IF TG_OP=''UPDATE'''") {
		t.Error("V181 must insert the successor transition as a separate guard branch")
	}

	down, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatalf("read V181 down migration: %v", err)
	}
	downSQL := string(down)
	if !strings.Contains(downSQL, "v_successor_branch") || !strings.Contains(downSQL, "v_updated := replace(v_updated,v_successor_branch,'')") {
		t.Error("V181 down migration must remove only the independent successor guard branch")
	}
}


func TestV181SupersessionSkipsArchivedTimetables(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "000181_timetable_superseded_version_draft.up.sql")
	migration, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V181 up migration: %v", err)
	}
	source := string(migration)
	for _, required := range []string{
		"archived_version.timetable_version_id=v_previous_version_id",
		"archived_version.timetable_version_id=version.id",
		"FROM public.timetable_version_archives archived_version",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("V181 must exclude archived timetable versions from supersession: missing %q", required)
		}
	}
}

func TestV181GuardRowDiffInstrumentation(t *testing.T) {
	definition := "CREATE FUNCTION guard() BEGIN\n      IF TG_OP='UPDATE' THEN RETURN NEW; END IF;\n      IF TG_OP='UPDATE' THEN RETURN NEW; END IF;\nEND"
	got, err := instrumentV181GuardRowDiff(definition)
	if err != nil {
		t.Fatalf("instrument guard: %v", err)
	}
	for _, required := range []string{
		"V181_ACTUAL_GUARD_ROW_DIFF",
		"jsonb_each(to_jsonb(OLD))",
		"jsonb_each(to_jsonb(NEW))",
		"scope_key",
		"IF TG_OP='UPDATE'",
	} {
		if !strings.Contains(got, required) {
			t.Errorf("instrumented guard is missing %q", required)
		}
	}
	if _, err := instrumentV181GuardRowDiff("CREATE FUNCTION guard() BEGIN NULL; END"); err == nil {
		t.Error("instrumentation unexpectedly accepted a missing successor marker")
	}
}

func TestV181GuardDiagnosticExtractsOnlyPublishedGuardBlock(t *testing.T) {
	migrationPath := filepath.Join("..", "..", "migrations", "000181_timetable_superseded_version_draft.up.sql")
	migrationSQL, err := os.ReadFile(migrationPath)
	if err != nil {
		t.Fatalf("read V181 up migration: %v", err)
	}
	block, err := extractV181PublishedGuardBlock(string(migrationSQL))
	if err != nil {
		t.Fatalf("extract published guard block: %v", err)
	}
	if !strings.HasPrefix(block, "DO $v181_published_guard$") {
		t.Fatalf("extracted block has unexpected prefix: %q", block[:min(len(block), 80)])
	}
	if !strings.HasSuffix(block, "$v181_published_guard$;") {
		t.Fatalf("extracted block has unexpected suffix")
	}
	if strings.Contains(block, "CREATE FUNCTION public.draft_superseded_timetable_version()") ||
		strings.Contains(block, "WITH candidates AS") {
		t.Fatal("guard diagnostic must not include the supersession trigger or backfill")
	}
}

func TestV181GuardDiagnosticRejectsMissingBlockMarkers(t *testing.T) {
	for _, migrationSQL := range []string{
		"",
		"DO $v181_published_guard$ BEGIN NULL; END;",
		"$v181_published_guard$;",
	} {
		if _, err := extractV181PublishedGuardBlock(migrationSQL); err == nil {
			t.Errorf("extractV181PublishedGuardBlock(%q) unexpectedly succeeded", migrationSQL)
		}
	}
}

func TestV181GuardDiagnosticShowsInstalledBranchAndTriggerOrder(t *testing.T) {
	definition := `CREATE FUNCTION guard() BEGIN
IF OLD.status='published' THEN
  IF TG_OP='UPDATE' AND NEW.status='draft' AND EXISTS (SELECT 1 FROM superseding_event) THEN
    RETURN NEW;
  END IF;
  IF TG_OP='UPDATE' AND EXISTS (SELECT 1 FROM withdrawal) THEN
    RETURN NEW;
  END IF;
  RAISE EXCEPTION 'published immutable';
END IF;
END`
	got := summarizeV181GuardDefinition(definition)
	for _, required := range []string{
		"published_branch_excerpt=",
		"superseding_event",
		"withdrawal",
		"RAISE EXCEPTION",
	} {
		if !strings.Contains(got, required) {
			t.Errorf("guard summary %q does not contain %q", got, required)
		}
	}
	if got := summarizeV181GuardDefinition("CREATE FUNCTION guard() BEGIN NULL; END"); got != "published_branch_excerpt=missing" {
		t.Errorf("missing-branch summary = %q", got)
	}
}


func TestV182RestoresReadOnlyPublicationAcademicYearLookup(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	upPath := filepath.Join(migrationsDir, "000182_restore_read_only_publish_academic_year_lookup.up.sql")
	downPath := filepath.Join(migrationsDir, "000182_restore_read_only_publish_academic_year_lookup.down.sql")

	up, err := os.ReadFile(upPath)
	if err != nil {
		t.Fatalf("read V182 up migration: %v", err)
	}
	upSQL := string(up)
	for _, required := range []string{
		"current_user <> 'school_owner'",
		"publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)",
		"FOR SHARE",
		"academic_years ay",
		"regexp_replace(",
		"v_lookup_statement",
		"v_updated",
		"school schedule write mutex must be acquired before publishing a timetable version",
		"has_table_privilege('school_runtime','public.academic_years','UPDATE')",
		"has_table_privilege('school_timetable_publisher','public.academic_years','UPDATE')",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("V182 up migration is missing %q", required)
		}
	}
	if strings.Contains(upSQL, "GRANT UPDATE ON TABLE public.academic_years") {
		t.Error("V182 must not widen school_owner academic_years privileges")
	}

	down, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatalf("read V182 down migration: %v", err)
	}
	downSQL := string(down)
	for _, required := range []string{
		"current_user <> 'school_owner'",
		"regexp_replace(",
		"academic_years ay",
		"FOR SHARE;",
	} {
		if !strings.Contains(downSQL, required) {
			t.Errorf("V182 down migration is missing %q", required)
		}
	}
}


func TestV182ValidationIsLocalAndRollbackOnly(t *testing.T) {
	mainSource, err := os.ReadFile("main.go")
	if err != nil {
		t.Fatalf("read migration command source: %v", err)
	}
	source := string(mainSource)
	for _, required := range []string{
		"func validateV182Transaction(",
		"cfg.DBName != \"school_management\"",
		"cfg.DBPort != \"5432\"",
		"DB_MIGRATION_ROLE=school_owner",
		"version != 181 || dirty",
		"000182_restore_read_only_publish_academic_year_lookup.up.sql",
		"has_table_privilege('school_runtime','public.academic_years','UPDATE')",
		"has_table_privilege('school_timetable_publisher','public.academic_years','UPDATE')",
		"tx.Rollback()",
		"validate-v182-transaction",
	} {
		if !strings.Contains(source, required) {
			t.Errorf("V182 rollback-only validation is missing %q", required)
		}
	}
	if strings.Contains(source, "tx.Commit()") {
		t.Error("V182 validation must never commit its transaction")
	}
}


func TestV183GrantsPublisherOnlyTheLifecycleReader(t *testing.T) {
	migrationsDir := filepath.Join("..", "..", "migrations")
	upPath := filepath.Join(migrationsDir, "000183_timetable_lifecycle_reader_publisher_execute.up.sql")
	downPath := filepath.Join(migrationsDir, "000183_timetable_lifecycle_reader_publisher_execute.down.sql")

	up, err := os.ReadFile(upPath)
	if err != nil {
		t.Fatalf("read V183 up migration: %v", err)
	}
	upSQL := string(up)
	for _, required := range []string{
		"current_user <> 'school_owner'",
		"read_timetable_publication_lifecycle_snapshot(bigint)",
		"pg_get_userbyid(p.proowner)",
		"p.prosecdef",
		"search_path=pg_catalog, public, pg_temp",
		"GRANT EXECUTE ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)",
		"TO school_timetable_publisher",
		"has_function_privilege('school_runtime'",
		"has_table_privilege('school_timetable_publisher'",
	} {
		if !strings.Contains(upSQL, required) {
			t.Errorf("V183 up migration is missing %q", required)
		}
	}
	if strings.Contains(upSQL, "GRANT SELECT") || strings.Contains(upSQL, "GRANT ALL") {
		t.Error("V183 must not grant direct lifecycle table access")
	}

	down, err := os.ReadFile(downPath)
	if err != nil {
		t.Fatalf("read V183 down migration: %v", err)
	}
	downSQL := string(down)
	if !strings.Contains(downSQL, "REVOKE ALL ON FUNCTION public.read_timetable_publication_lifecycle_snapshot(BIGINT)") ||
		!strings.Contains(downSQL, "FROM school_timetable_publisher") {
		t.Error("V183 down migration must revoke only publisher execution on the lifecycle reader")
	}
}
