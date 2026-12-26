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
	"github.com/golang-migrate/migrate/v4/source"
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


// extractV181PublishedGuardBlock returns only the guard-rewrite DO block. It is
// used by rollback-only diagnostics to inspect the rewritten trigger function
// without running the V181 backfill or creating the supersession trigger.
func extractV181PublishedGuardBlock(migrationSQL string) (string, error) {
	const startMarker = "DO $v181_published_guard$"
	const endMarker = "$v181_published_guard$;"
	start := strings.Index(migrationSQL, startMarker)
	if start < 0 {
		return "", fmt.Errorf("V181 published-guard DO block start marker is missing")
	}
	endOffset := strings.Index(migrationSQL[start+len(startMarker):], endMarker)
	if endOffset < 0 {
		return "", fmt.Errorf("V181 published-guard DO block end marker is missing")
	}
	end := start + len(startMarker) + endOffset + len(endMarker)
	return migrationSQL[start:end], nil
}



 // instrumentV181GuardRowDiff inserts a rollback-only diagnostic immediately
// before the successor branch. It reports every OLD/NEW column difference
// visible to the trigger, without changing the migration itself.
func instrumentV181GuardRowDiff(definition string) (string, error) {
	const marker = "      IF TG_OP='UPDATE'"
	if !strings.Contains(definition, marker) {
		return "", fmt.Errorf("V181 successor UPDATE branch marker is missing")
	}
	const probe = `      RAISE EXCEPTION 'V181_ACTUAL_GUARD_ROW_DIFF: %',
        COALESCE((
          SELECT string_agg(
                   format('%s old=%s new=%s',
                     COALESCE(old_field.key,new_field.key),
                     COALESCE(old_field.value::TEXT,'<missing>'),
                     COALESCE(new_field.value::TEXT,'<missing>')),
                   '; ' ORDER BY COALESCE(old_field.key,new_field.key))
            FROM jsonb_each(to_jsonb(OLD)) old_field
            FULL JOIN jsonb_each(to_jsonb(NEW)) new_field USING (key)
           WHERE COALESCE(old_field.key,new_field.key) <> ALL (
                   ARRAY['status','auto_publish','updated_by_principal_id','updated_at','scope_key']::TEXT[])
             AND old_field.value IS DISTINCT FROM new_field.value
        ), '<none>');
      IF TG_OP='UPDATE'`
	return strings.Replace(definition, marker, probe, 1), nil
}
 // summarizeV181GuardDefinition captures the rewritten published-version branch and
// the ordered BEFORE triggers so rollback-only diagnostics show the exact guard
// text PostgreSQL installed, not merely the presence of an insertion marker.
func summarizeV181GuardDefinition(definition string) string {
	const marker = "IF OLD.status='published' THEN"
	start := strings.Index(definition, marker)
	if start < 0 {
		return "published_branch_excerpt=missing"
	}
	end := strings.Index(definition[start:], "RAISE EXCEPTION")
	if end < 0 {
		end = min(len(definition)-start, 3200)
	} else {
		end += len("RAISE EXCEPTION")
		if end > 3200 {
			end = 3200
		}
	}
	excerpt := strings.Join(strings.Fields(definition[start:start+end]), " ")
	return "published_branch_excerpt=" + excerpt
}

// validateV181Transaction executes V181 against the approved local schema inside
 // a transaction that is always rolled back. It never changes schema_migrations.
func validateV181Transaction(cfg config.Config, dbURL *url.URL, m *migrate.Migrate) error {
	host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
	if cfg.DBName != "school_management" || cfg.DBPort != "5432" ||
		(host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return fmt.Errorf("V181 transaction validation is restricted to local school_management on port 5432")
	}
	if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
		return fmt.Errorf("V181 transaction validation requires DB_MIGRATION_ROLE=school_owner")
	}
	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state before V181 validation: %w", err)
	}
	if version != 180 || dirty {
		return fmt.Errorf("V181 transaction validation requires migration state 180/false; found %d/%t", version, dirty)
	}

	db, err := sql.Open("postgres", dbURL.String())
	if err != nil {
		return fmt.Errorf("open V181 validation connection: %w", err)
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin V181 rollback-only transaction: %w", err)
	}
	defer tx.Rollback()

	var databaseName, currentUser, sessionUser, serverAddress string
	var tableVersion int64
	var tableDirty bool
	err = tx.QueryRow(`
		SELECT current_database(), current_user, session_user,
		       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
		  FROM public.schema_migrations
	`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &tableVersion, &tableDirty)
	if err != nil {
		return fmt.Errorf("read V181 validation preflight: %w", err)
	}
	if databaseName != "school_management" || currentUser != "school_owner" ||
		sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" ||
		tableVersion != 180 || tableDirty {
		return fmt.Errorf("V181 validation preflight rejected unexpected database/session/state: database=%s current_user=%s session_user=%s server=%s state=%d/%t",
			databaseName, currentUser, sessionUser, serverAddress, tableVersion, tableDirty)
	}

	migrationSQL, err := os.ReadFile(filepath.Join("migrations", "000181_timetable_superseded_version_draft.up.sql"))
	if err != nil {
		return fmt.Errorf("read V181 up migration: %w", err)
	}
	if _, err := tx.Exec("SAVEPOINT v181_apply"); err != nil {
		return fmt.Errorf("create V181 validation savepoint: %w", err)
	}
	if _, err := tx.Exec(string(migrationSQL)); err != nil {
		// Roll back only the failed migration statement batch to the savepoint,
		// then inspect the untouched V180 data to identify the exact Published
		// row whose guard rejected the supersession transition.
		if _, rollbackErr := tx.Exec("ROLLBACK TO SAVEPOINT v181_apply"); rollbackErr != nil {
			return fmt.Errorf("V181 SQL failed (%v); could not restore diagnostic savepoint: %w", err, rollbackErr)
		}

		// Re-run only the published-guard rewrite inside the same rollback-only
		// transaction. This exposes the exact pg_get_functiondef result that the
		// failed full migration rolled back, without running the backfill.
		guardRewriteDiagnostic := "not inspected"
		guardBlock, guardBlockErr := extractV181PublishedGuardBlock(string(migrationSQL))
		if guardBlockErr != nil {
			guardRewriteDiagnostic = "could not isolate guard block: " + guardBlockErr.Error()
		} else if _, guardExecErr := tx.Exec(guardBlock); guardExecErr != nil {
			guardRewriteDiagnostic = "isolated guard rewrite failed: " + guardExecErr.Error()
			if _, rollbackErr := tx.Exec("ROLLBACK TO SAVEPOINT v181_apply"); rollbackErr != nil {
				return fmt.Errorf("V181 SQL failed (%v); isolated guard rewrite failed (%v); could not restore savepoint: %w", err, guardExecErr, rollbackErr)
			}
		} else {
			var rewrittenDefinition string
			if readErr := tx.QueryRow("SELECT pg_catalog.pg_get_functiondef('public.guard_v117_published_timetable_content()'::regprocedure)").Scan(&rewrittenDefinition); readErr != nil {
				guardRewriteDiagnostic = "could not read rewritten guard definition: " + readErr.Error()
			} else {
				var triggerOrder string
				triggerRows, triggerErr := tx.Query(`
					SELECT t.tgname || ':' || pg_catalog.pg_get_triggerdef(t.oid)
					  FROM pg_catalog.pg_trigger t
				 WHERE t.tgrelid='public.timetable_versions'::regclass
				   AND NOT t.tgisinternal
				 ORDER BY t.tgname
				`)
				if triggerErr != nil {
					triggerOrder = "trigger_metadata_error=" + triggerErr.Error()
				} else {
					var triggerParts []string
					for triggerRows.Next() {
						var trigger string
						if scanErr := triggerRows.Scan(&trigger); scanErr != nil {
							triggerParts = append(triggerParts, "trigger_scan_error="+scanErr.Error())
							break
						}
						triggerParts = append(triggerParts, trigger)
					}
					if rowsErr := triggerRows.Err(); rowsErr != nil {
						triggerParts = append(triggerParts, "trigger_rows_error="+rowsErr.Error())
					}
					triggerRows.Close()
					triggerOrder = "ordered_triggers=" + strings.Join(triggerParts, " | ")
				}
				guardRewriteDiagnostic = fmt.Sprintf(
					"isolated rewrite succeeded: superseding_event=%t successor_branch=%t future_withdrawal_date_rule=%t; %s; %s",
					strings.Contains(rewrittenDefinition, "superseding_event"),
					strings.Contains(rewrittenDefinition, "IF TG_OP='UPDATE'"),
					strings.Contains(rewrittenDefinition, "withdrawal.effective_school_date=GREATEST"),
					summarizeV181GuardDefinition(rewrittenDefinition),
					triggerOrder,
				)
 
				instrumentedDefinition, instrumentErr := instrumentV181GuardRowDiff(rewrittenDefinition)
				if instrumentErr != nil {
					guardRewriteDiagnostic += "; row_diff_instrumentation_error=" + instrumentErr.Error()
				} else if _, instrumentExecErr := tx.Exec(instrumentedDefinition); instrumentExecErr != nil {
					guardRewriteDiagnostic += "; row_diff_instrumentation_install_error=" + instrumentExecErr.Error()
				} else {
					guardRewriteDiagnostic += "; actual_trigger_row_diff=instrumented"
				}

			}
			// Keep the isolated rewritten guard installed while probing each exact
			// backfill UPDATE below. The outer transaction is rollback-only, so
			// the deferred tx.Rollback safely discards this diagnostic rewrite.
		}


		// Exercise the exact backfill UPDATE against each candidate while the
		// rewritten guard is installed. Each row gets its own savepoint so a
		// rejected trigger update can be reported without poisoning the outer
		// rollback-only diagnostic transaction.
		var probeDetails []string
		probeRows, probeQueryErr := tx.Query(`
			SELECT DISTINCT ON (version.id) version.id
			  FROM public.timetable_versions version
			  JOIN public.timetable_publications publication
			    ON publication.timetable_version_id=version.id
			   AND publication.school_id=version.school_id
			  JOIN public.timetable_publication_lifecycle_events published_event
			    ON published_event.publication_id=publication.id
			   AND published_event.school_id=publication.school_id
			   AND published_event.event_type='published'
			  JOIN public.timetable_publication_lifecycle_events successor_event
			    ON successor_event.predecessor_event_id=published_event.id
			   AND successor_event.school_id=published_event.school_id
			   AND successor_event.event_type='published'
			  JOIN public.timetable_publications successor_publication
			    ON successor_publication.id=successor_event.publication_id
			   AND successor_publication.school_id=successor_event.school_id
			 WHERE version.status='published'
			   AND successor_publication.timetable_version_id<>version.id
			 ORDER BY version.id,published_event.id DESC
			 LIMIT 50
		`)
		if probeQueryErr != nil {
			return fmt.Errorf("V181 SQL failed (%v); could not list exact backfill probe rows: %w", err, probeQueryErr)
		}
		var probeVersionIDs []int64
		for probeRows.Next() {
			var id int64
			if scanErr := probeRows.Scan(&id); scanErr != nil {
				probeRows.Close()
				return fmt.Errorf("V181 SQL failed (%v); could not read backfill probe row: %w", err, scanErr)
			}
			probeVersionIDs = append(probeVersionIDs, id)
		}
		probeRowsErr := probeRows.Err()
		probeRows.Close()
		if probeRowsErr != nil {
			return fmt.Errorf("V181 SQL failed (%v); reading backfill probe rows failed: %w", err, probeRowsErr)
		}
		for _, id := range probeVersionIDs {
			if _, savepointErr := tx.Exec("SAVEPOINT v181_probe_row"); savepointErr != nil {
				return fmt.Errorf("V181 SQL failed (%v); could not create row probe savepoint: %w", err, savepointErr)
			}
			_, updateErr := tx.Exec(`
				UPDATE public.timetable_versions version
				   SET status='draft',
				       auto_publish=FALSE,
				       updated_by_principal_id=candidate.actor_principal_id,
				       updated_at=statement_timestamp()
				  FROM (
				    SELECT successor_event.actor_principal_id
				      FROM public.timetable_publications publication
				      JOIN public.timetable_publication_lifecycle_events published_event
				        ON published_event.publication_id=publication.id
				       AND published_event.school_id=publication.school_id
				       AND published_event.event_type='published'
				      JOIN public.timetable_publication_lifecycle_events successor_event
				        ON successor_event.predecessor_event_id=published_event.id
				       AND successor_event.school_id=published_event.school_id
				       AND successor_event.event_type='published'
				      JOIN public.timetable_publications successor_publication
				        ON successor_publication.id=successor_event.publication_id
				       AND successor_publication.school_id=successor_event.school_id
				     WHERE publication.timetable_version_id=$1
				       AND successor_publication.timetable_version_id<>$1
				     ORDER BY published_event.id DESC
				     LIMIT 1
				  ) candidate
				 WHERE version.id=$1
				   AND version.status='published'
			`, id)
			if updateErr != nil {
				probeDetails = append(probeDetails, fmt.Sprintf("version=%d actual_update=rejected error=%v", id, updateErr))
			} else {
				probeDetails = append(probeDetails, fmt.Sprintf("version=%d actual_update=accepted", id))
			}
			if _, rollbackErr := tx.Exec("ROLLBACK TO SAVEPOINT v181_probe_row"); rollbackErr != nil {
				return fmt.Errorf("V181 SQL failed (%v); could not roll back row probe version %d: %w", err, id, rollbackErr)
			}
			if _, releaseErr := tx.Exec("RELEASE SAVEPOINT v181_probe_row"); releaseErr != nil {
				return fmt.Errorf("V181 SQL failed (%v); could not release row probe version %d: %w", err, id, releaseErr)
			}
		}
		if len(probeDetails) == 0 {
			probeDetails = append(probeDetails, "no candidate rows found for exact UPDATE probe")
		}

		rows, diagnosticErr := tx.Query(`
			WITH candidates AS (
			  SELECT DISTINCT ON (version.id)
			         version.id AS version_id,
			         version.school_id,
			         version.academic_year_id AS version_academic_year_id,
			         version.auto_publish AS old_auto_publish,
			         version.updated_by_principal_id AS old_updated_by,
			         successor_event.actor_principal_id,
			         publication.id AS superseded_publication_id,
			         publication.academic_year_id AS publication_academic_year_id,
			         published_event.id AS published_event_id,
			         successor_event.id AS successor_event_id,
			         successor_event.predecessor_event_id,
			         successor_event.publication_id AS successor_publication_id,
			         successor_publication.timetable_version_id AS successor_version_id,
			         to_jsonb(version) AS old_version_json
			    FROM public.timetable_versions version
			    JOIN public.timetable_publications publication
			      ON publication.timetable_version_id=version.id
			     AND publication.school_id=version.school_id
			    JOIN public.timetable_publication_lifecycle_events published_event
			      ON published_event.publication_id=publication.id
			     AND published_event.school_id=publication.school_id
			     AND published_event.event_type='published'
			    JOIN public.timetable_publication_lifecycle_events successor_event
			      ON successor_event.predecessor_event_id=published_event.id
			     AND successor_event.school_id=published_event.school_id
			     AND successor_event.event_type='published'
			    JOIN public.timetable_publications successor_publication
			      ON successor_publication.id=successor_event.publication_id
			     AND successor_publication.school_id=successor_event.school_id
			   WHERE version.status='published'
			     AND successor_publication.timetable_version_id<>version.id
			   ORDER BY version.id,published_event.id DESC
			)
			SELECT version_id,school_id,version_academic_year_id,
			       superseded_publication_id,publication_academic_year_id,
			       published_event_id,successor_event_id,predecessor_event_id,
			       actor_principal_id,successor_publication_id,successor_version_id,
			       (version_academic_year_id=publication_academic_year_id) AS academic_year_matches,
			       (actor_principal_id IS NOT NULL) AS actor_present,
			       (successor_publication_id<>superseded_publication_id) AS distinct_publication,
			       (successor_version_id<>version_id) AS distinct_version,
			       (old_version_json->>'status'='published') AS old_status_published,
			       (actor_principal_id IS NOT NULL) AS updater_available,
			       (
			         (old_version_json || jsonb_build_object(
			           'status','draft','auto_publish',FALSE,
			           'updated_by_principal_id',actor_principal_id,
			           'updated_at',statement_timestamp()
			         )) - ARRAY['status','auto_publish','updated_by_principal_id','updated_at','scope_key']::TEXT[]
			       ) IS NOT DISTINCT FROM
			       (old_version_json - ARRAY['status','auto_publish','updated_by_principal_id','updated_at','scope_key']::TEXT[])
			         AS non_lifecycle_fields_unchanged,
			       EXISTS (
			         SELECT 1
			           FROM public.timetable_publication_lifecycle_events superseding_event
			           JOIN public.timetable_publication_lifecycle_events prior_publish_event
			             ON prior_publish_event.id=superseding_event.predecessor_event_id
			            AND prior_publish_event.school_id=superseding_event.school_id
			           JOIN public.timetable_publications prior_publication
			             ON prior_publication.id=prior_publish_event.publication_id
			            AND prior_publication.school_id=prior_publish_event.school_id
			          WHERE superseding_event.school_id=candidates.school_id
			            AND superseding_event.event_type='published'
			            AND superseding_event.actor_principal_id=candidates.actor_principal_id
			            AND prior_publish_event.event_type='published'
			            AND prior_publication.timetable_version_id=candidates.version_id
			            AND prior_publication.academic_year_id=candidates.version_academic_year_id
			            AND superseding_event.publication_id<>prior_publication.id
			       ) AS independent_successor_predicate_matches,
			       old_auto_publish,old_updated_by
			  FROM candidates
			 ORDER BY version_id
			 LIMIT 50
		`)
		if diagnosticErr != nil {
			return fmt.Errorf("V181 SQL failed inside rollback-only transaction (%v); supersession diagnostics also failed: %w", err, diagnosticErr)
		}
		defer rows.Close()
		var details []string
		for rows.Next() {
			var versionID, schoolID, versionAY, publicationID, publicationAY, publishedEventID, successorEventID, actorID, successorPublicationID, successorVersionID int64
			var predecessorEventID sql.NullInt64
			var ayMatches, actorPresent, distinctPublication, distinctVersion bool
			var oldStatusPublished, updaterAvailable, fieldsUnchanged, successorPredicateMatches bool
			var oldAutoPublish sql.NullBool
			var oldUpdatedBy sql.NullInt64
			if scanErr := rows.Scan(&versionID,&schoolID,&versionAY,&publicationID,&publicationAY,&publishedEventID,&successorEventID,&predecessorEventID,&actorID,&successorPublicationID,&successorVersionID,&ayMatches,&actorPresent,&distinctPublication,&distinctVersion,&oldStatusPublished,&updaterAvailable,&fieldsUnchanged,&successorPredicateMatches,&oldAutoPublish,&oldUpdatedBy); scanErr != nil {
				return fmt.Errorf("V181 SQL failed (%v); read supersession diagnostic row: %w", err, scanErr)
			}
			details = append(details, fmt.Sprintf("version=%d school=%d version_ay=%d publication=%d publication_ay=%d publish_event=%d successor_event=%d predecessor_event=%v actor=%d successor_publication=%d successor_version=%d academic_year_matches=%t actor_present=%t distinct_publication=%t distinct_version=%t old_status_published=%t updater_available=%t non_lifecycle_fields_unchanged=%t independent_successor_predicate_matches=%t old_auto_publish=%v old_updated_by=%v",
				versionID,schoolID,versionAY,publicationID,publicationAY,publishedEventID,successorEventID,predecessorEventID,actorID,successorPublicationID,successorVersionID,ayMatches,actorPresent,distinctPublication,distinctVersion,oldStatusPublished,updaterAvailable,fieldsUnchanged,successorPredicateMatches,oldAutoPublish,oldUpdatedBy))
		}
		if rowsErr := rows.Err(); rowsErr != nil {
			return fmt.Errorf("V181 SQL failed (%v); read supersession diagnostic rows: %w", err, rowsErr)
		}
		if len(details)==0 {
			details=append(details,"no Published version has a direct published successor in the existing lifecycle chain; inspect other timetable_versions BEFORE UPDATE triggers")
		}
		return fmt.Errorf("V181 SQL failed inside rollback-only transaction (database changes rolled back): %w; guard rewrite diagnostic: %s; exact backfill UPDATE probes: %s; supersession diagnostics: %s",err,guardRewriteDiagnostic,strings.Join(probeDetails,"; "),strings.Join(details,"; "))
	}
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("rollback successful V181 validation transaction: %w", err)
	}

	version, dirty, err = m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state after V181 rollback: %w", err)
	}
	if version != 180 || dirty {
		return fmt.Errorf("V181 validation did not leave migration state at 180/false; found %d/%t", version, dirty)
	}
	return nil
}

// validateV182Transaction executes the narrow V182 function rewrite against the
// approved local database inside a transaction that is always rolled back.
func validateV182Transaction(cfg config.Config, dbURL *url.URL, m *migrate.Migrate) error {
	host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
	if cfg.DBName != "school_management" || cfg.DBPort != "5432" ||
		(host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return fmt.Errorf("V182 transaction validation is restricted to local school_management on port 5432")
	}
	if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
		return fmt.Errorf("V182 transaction validation requires DB_MIGRATION_ROLE=school_owner")
	}
	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state before V182 validation: %w", err)
	}
	if version != 181 || dirty {
		return fmt.Errorf("V182 transaction validation requires migration state 181/false; found %d/%t", version, dirty)
	}

	db, err := sql.Open("postgres", dbURL.String())
	if err != nil {
		return fmt.Errorf("open V182 validation connection: %w", err)
	}
	defer db.Close()

	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin V182 rollback-only transaction: %w", err)
	}
	defer tx.Rollback()

	var databaseName, currentUser, sessionUser, serverAddress string
	var tableVersion int64
	var tableDirty bool
	err = tx.QueryRow(`
		SELECT current_database(), current_user, session_user,
		       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
		  FROM public.schema_migrations
	`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &tableVersion, &tableDirty)
	if err != nil {
		return fmt.Errorf("read V182 validation preflight: %w", err)
	}
	if databaseName != "school_management" || currentUser != "school_owner" ||
		sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" ||
		tableVersion != 181 || tableDirty {
		return fmt.Errorf("V182 validation preflight rejected unexpected database/session/state: database=%s current_user=%s session_user=%s server=%s state=%d/%t",
			databaseName, currentUser, sessionUser, serverAddress, tableVersion, tableDirty)
	}

	migrationSQL, err := os.ReadFile(filepath.Join("migrations", "000182_restore_read_only_publish_academic_year_lookup.up.sql"))
	if err != nil {
		return fmt.Errorf("read V182 up migration: %w", err)
	}
	if _, err := tx.Exec(string(migrationSQL)); err != nil {
		return fmt.Errorf("V182 SQL failed inside rollback-only transaction: %w", err)
	}

	var definition string
	if err := tx.QueryRow(`
		SELECT pg_catalog.pg_get_functiondef(
		  'public.publish_timetable_version_unverified(bigint,bigint,bigint,bigint,date,text,bigint)'::regprocedure
		)
	`).Scan(&definition); err != nil {
		return fmt.Errorf("read V182 publication function after rewrite: %w", err)
	}
	lookupStart := strings.Index(definition, "FROM public.academic_years ay")
	if lookupStart < 0 {
		return fmt.Errorf("V182 publication function lost its academic-year lookup")
	}
	lookupEnd := strings.Index(definition[lookupStart:], "IF NOT FOUND")
	if lookupEnd < 0 || strings.Contains(definition[lookupStart:lookupStart+lookupEnd], "FOR SHARE") {
		return fmt.Errorf("V182 publication academic-year lookup still requests a row lock")
	}

	var runtimeSelect, runtimeUpdate, publisherSelect, publisherUpdate bool
	if err := tx.QueryRow(`
		SELECT has_table_privilege('school_runtime','public.academic_years','SELECT'),
		       has_table_privilege('school_runtime','public.academic_years','UPDATE'),
		       has_table_privilege('school_timetable_publisher','public.academic_years','SELECT'),
		       has_table_privilege('school_timetable_publisher','public.academic_years','UPDATE')
	`).Scan(&runtimeSelect, &runtimeUpdate, &publisherSelect, &publisherUpdate); err != nil {
		return fmt.Errorf("verify V182 runtime/publisher academic-year isolation: %w", err)
	}
	if runtimeSelect || runtimeUpdate || publisherSelect || publisherUpdate {
		return fmt.Errorf("V182 expected runtime and publisher academic_years privileges SELECT=false UPDATE=false; found runtime=%t/%t publisher=%t/%t",
			runtimeSelect, runtimeUpdate, publisherSelect, publisherUpdate)
	}

	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("rollback V182 validation transaction: %w", err)
	}
	version, dirty, err = m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state after V182 rollback: %w", err)
	}
	if version != 181 || dirty {
		return fmt.Errorf("V182 validation did not leave migration state at 181/false; found %d/%t", version, dirty)
	}
	return nil
}

// validateV206Transaction executes V206 without its outer BEGIN/COMMIT inside a
// rollback-only transaction. This exposes the exact SQL/assertion failure while
// preserving the dirty marker and all schema objects.
func validateV206Transaction(cfg config.Config, dbURL *url.URL, m *migrate.Migrate) error {
	host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
	if cfg.DBName != "school_management" || cfg.DBPort != "5432" ||
		(host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return fmt.Errorf("V206 transaction validation is restricted to local school_management on port 5432")
	}
	if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
		return fmt.Errorf("V206 transaction validation requires DB_MIGRATION_ROLE=school_owner")
	}
	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state before V206 validation: %w", err)
	}
	if version != 206 || !dirty {
		return fmt.Errorf("V206 transaction validation requires migration state 206/true; found %d/%t", version, dirty)
	}

	db, err := sql.Open("postgres", dbURL.String())
	if err != nil {
		return fmt.Errorf("open V206 validation connection: %w", err)
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("begin V206 rollback-only transaction: %w", err)
	}
	defer tx.Rollback()

	var databaseName, currentUser, sessionUser, serverAddress string
	var tableVersion int64
	var tableDirty bool
	err = tx.QueryRow(`
		SELECT current_database(), current_user, session_user,
		       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
		  FROM public.schema_migrations
	`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &tableVersion, &tableDirty)
	if err != nil {
		return fmt.Errorf("read V206 validation preflight: %w", err)
	}
	if databaseName != "school_management" || currentUser != "school_owner" ||
		sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" ||
		tableVersion != 206 || !tableDirty {
		return fmt.Errorf("V206 validation preflight rejected unexpected database/session/state: database=%s current_user=%s session_user=%s server=%s state=%d/%t",
			databaseName, currentUser, sessionUser, serverAddress, tableVersion, tableDirty)
	}

	migrationSQL, err := os.ReadFile(filepath.Join("migrations", "000206_recipient_scoped_timetable_publication_alerts.up.sql"))
	if err != nil {
		return fmt.Errorf("read V206 up migration: %w", err)
	}
	sqlText := strings.TrimSpace(string(migrationSQL))
	if !strings.HasPrefix(strings.ToUpper(sqlText), "BEGIN;") ||
		!strings.HasSuffix(strings.ToUpper(sqlText), "COMMIT;") {
		return fmt.Errorf("V206 migration must have its expected outer BEGIN/COMMIT wrapper")
	}
	sqlText = strings.TrimSpace(sqlText[len("BEGIN;"):])
	sqlText = strings.TrimSpace(sqlText[:len(sqlText)-len("COMMIT;")])
	if _, err := tx.Exec(sqlText); err != nil {
		return fmt.Errorf("V206 SQL failed inside rollback-only transaction: %w", err)
	}
	if err := tx.Rollback(); err != nil {
		return fmt.Errorf("rollback V206 validation transaction: %w", err)
	}
	version, dirty, err = m.Version()
	if err != nil {
		return fmt.Errorf("inspect migration state after V206 rollback: %w", err)
	}
	if version != 206 || !dirty {
		return fmt.Errorf("V206 validation did not preserve migration state at 206/true; found %d/%t", version, dirty)
	}
	return nil
}


// recoverV206DirtyMarker resets only the failed local V206 dirty marker after
// proving the entire V206 schema transaction rolled back. It executes no SQL DDL.
func recoverV206DirtyMarker(cfg config.Config, dbURL *url.URL, m *migrate.Migrate) error {
	host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
	if cfg.DBName != "school_management" || cfg.DBPort != "5432" ||
		(host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return fmt.Errorf("V206 dirty recovery is restricted to local school_management on port 5432")
	}
	if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
		return fmt.Errorf("V206 dirty recovery requires DB_MIGRATION_ROLE=school_owner")
	}
	db, err := sql.Open("postgres", dbURL.String())
	if err != nil {
		return fmt.Errorf("open V206 recovery verification connection: %w", err)
	}
	defer db.Close()

	var databaseName, currentUser, sessionUser, serverAddress string
	var directVersion int64
	var directDirty bool
	err = db.QueryRow(`
		SELECT current_database(),current_user,session_user,
		       COALESCE(inet_server_addr()::text,'local-socket'),version,dirty
		  FROM public.schema_migrations
	`).Scan(&databaseName,&currentUser,&sessionUser,&serverAddress,&directVersion,&directDirty)
	if err != nil {
		return fmt.Errorf("read direct V206 recovery state: %w", err)
	}
	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("inspect V206 migration state: %w", err)
	}
	if databaseName != "school_management" || currentUser != "school_owner" ||
		sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" ||
		directVersion != 206 || !directDirty || version != 206 || !dirty ||
		directVersion != int64(version) || directDirty != dirty {
		return fmt.Errorf("V206 recovery refused: unexpected database/session/state database=%s current_user=%s session_user=%s server=%s direct=%d/%t migrate=%d/%t; no changes made",
			databaseName,currentUser,sessionUser,serverAddress,directVersion,directDirty,version,dirty)
	}

	var rolledBack bool
	err = db.QueryRow(`
		SELECT
		  to_regclass('public.timetable_publication_alert_recipient_states') IS NULL
		  AND to_regclass('public.ix_timetable_publication_alert_recipient_pending') IS NULL
		  AND to_regprocedure('public.refresh_timetable_applied_alerts()') IS NULL
		  AND to_regprocedure('public.timetable_publication_alert_is_for_principal(bigint,bigint,bigint)') IS NULL
		  AND to_regprocedure('public.list_timetable_publication_alerts(bigint,bigint)') IS NOT NULL
		  AND to_regprocedure('public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)') IS NOT NULL
		  AND position('recipient_states' IN pg_catalog.pg_get_functiondef('public.list_timetable_publication_alerts(bigint,bigint)'::regprocedure))=0
		  AND position('recipient_states' IN pg_catalog.pg_get_functiondef('public.acknowledge_timetable_publication_alert(bigint,bigint,bigint)'::regprocedure))=0
		  AND position('refresh_timetable_applied_alerts' IN pg_catalog.pg_get_functiondef('public.refresh_timetable_publication_alerts()'::regprocedure))=0
		  AND NOT EXISTS (
		    SELECT 1 FROM pg_catalog.pg_constraint
		     WHERE conrelid='public.timetable_publication_alerts'::regclass
		       AND conname='timetable_publication_alerts_alert_type_check'
		       AND pg_catalog.pg_get_constraintdef(oid) LIKE '%timetable_applied%'
		  )
	`).Scan(&rolledBack)
	if err != nil {
		return fmt.Errorf("verify V206 pre-migration catalog state: %w", err)
	}
	if !rolledBack {
		return fmt.Errorf("V206 recovery refused: partial V206 objects or changed function/constraint definitions detected; no changes made")
	}
	if err := m.Force(205); err != nil {
		return fmt.Errorf("reset verified V206 dirty marker to version 205: %w", err)
	}
	fmt.Fprintln(os.Stdout, "Verified V206 transaction fully rolled back; local dirty marker reset to version 205. No migration SQL was executed.")
	return nil
}


// recoverV207DirtyMarker resets only the failed local V207 dirty marker after
// proving that none of V207's column grants were applied. It executes no SQL DDL.
func recoverV207DirtyMarker(cfg config.Config, dbURL *url.URL, m *migrate.Migrate) error {
	host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
	if cfg.DBName != "school_management" || cfg.DBPort != "5432" ||
		(host != "127.0.0.1" && host != "localhost" && host != "::1") {
		return fmt.Errorf("V207 dirty recovery is restricted to local school_management on port 5432")
	}
	if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
		return fmt.Errorf("V207 dirty recovery requires DB_MIGRATION_ROLE=school_owner")
	}

	db, err := sql.Open("postgres", dbURL.String())
	if err != nil {
		return fmt.Errorf("open V207 recovery verification connection: %w", err)
	}
	defer db.Close()

	var databaseName, currentUser, sessionUser, serverAddress string
	var directVersion int64
	var directDirty bool
	err = db.QueryRow(`
		SELECT current_database(), current_user, session_user,
		       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
		  FROM public.schema_migrations
	`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &directVersion, &directDirty)
	if err != nil {
		return fmt.Errorf("read direct V207 recovery state: %w", err)
	}

	version, dirty, err := m.Version()
	if err != nil {
		return fmt.Errorf("inspect V207 migration state: %w", err)
	}
	if databaseName != "school_management" || currentUser != "school_owner" ||
		sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" ||
		directVersion != 207 || !directDirty || version != 207 || !dirty ||
		directVersion != int64(version) || directDirty != dirty {
		return fmt.Errorf("V207 recovery refused: unexpected database/session/state database=%s current_user=%s session_user=%s server=%s direct=%d/%t migrate=%d/%t; no changes made",
			databaseName, currentUser, sessionUser, serverAddress, directVersion, directDirty, version, dirty)
	}

	var rolledBack bool
	err = db.QueryRow(`
		SELECT to_regclass('public.parent_accounts') IS NOT NULL
		  AND EXISTS (
		    SELECT 1 FROM pg_catalog.pg_attribute
		     WHERE attrelid='public.parent_accounts'::regclass
		       AND attname='principal_id' AND NOT attisdropped
		  )
		  AND EXISTS (
		    SELECT 1 FROM pg_catalog.pg_attribute
		     WHERE attrelid='public.parent_accounts'::regclass
		       AND attname='mobile_verified_at' AND NOT attisdropped
		  )
		  AND NOT pg_catalog.has_column_privilege(
		        'school_owner','public.parent_accounts','principal_id','SELECT')
		  AND NOT pg_catalog.has_column_privilege(
		        'school_owner','public.parent_accounts','mobile_verified_at','SELECT')
		  AND NOT pg_catalog.has_column_privilege(
		        'school_runtime','public.parent_accounts','principal_id','SELECT')
		  AND NOT pg_catalog.has_column_privilege(
		        'school_runtime','public.parent_accounts','mobile_verified_at','SELECT')
		  AND NOT pg_catalog.has_column_privilege(
		        'school_timetable_publisher','public.parent_accounts','principal_id','SELECT')
		  AND NOT pg_catalog.has_column_privilege(
		        'school_timetable_publisher','public.parent_accounts','mobile_verified_at','SELECT')
	`).Scan(&rolledBack)
	if err != nil {
		return fmt.Errorf("verify V207 pre-migration privilege state: %w", err)
	}
	if !rolledBack {
		return fmt.Errorf("V207 recovery refused: one or more V207 grants may be present or required columns are missing; no changes made")
	}

	if err := m.Force(206); err != nil {
		return fmt.Errorf("reset verified V207 dirty marker to version 206: %w", err)
	}
	fmt.Fprintln(os.Stdout, "Verified V207 grants are absent for owner, runtime, and publisher roles; local dirty marker reset to version 206. No migration SQL was executed.")
	return nil
}


func main() {
	steps := flag.Int("steps", 0, "apply at most this many migrations; zero applies all pending migrations")
	recoverV169Dirty := flag.Bool("recover-v169-dirty", false, "reset only the verified local V169 dirty marker to version 168")
	recoverV181Dirty := flag.Bool("recover-v181-dirty", false, "reset only the verified local V181 dirty marker to version 180 when V181 changes are absent")
	recoverV192Dirty := flag.Bool("recover-v192-dirty", false, "reset only the verified local V192 dirty marker to version 191 when all V192 function patches are absent")
	recoverV199Dirty := flag.Bool("recover-v199-dirty", false, "reset only the verified local V199 dirty marker to version 198 when all V199 function changes are absent")
	recoverV206Dirty := flag.Bool("recover-v206-dirty", false, "reset only the verified local V206 dirty marker to version 205 when the complete V206 transaction is absent")
	recoverV207Dirty := flag.Bool("recover-v207-dirty", false, "reset only the verified local V207 dirty marker to version 206 when all V207 column grants are absent")
	validateV181 := flag.Bool("validate-v181-transaction", false, "execute V181 against local school_management in a transaction that is always rolled back")
	validateV182 := flag.Bool("validate-v182-transaction", false, "execute V182 against local school_management in a transaction that is always rolled back")
	validateV206 := flag.Bool("validate-v206-transaction", false, "execute V206 against local school_management in a transaction that is always rolled back")
	diagnoseMigrationState := flag.Bool("diagnose-migration-state", false, "compare golang-migrate state with the migration connection state without modifying the database")
	diagnoseV192V193Catalog := flag.Bool("diagnose-v192-v193-catalog", false, "read-only verification of V192 writer guards and V193 catalog objects")
	diagnoseMigrationSequence := flag.Bool("diagnose-migration-sequence", false, "read-only listing of migration source versions and the next version after 191")
	flag.Parse()
	if *validateV206 && (*steps != 0 || *recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *validateV181 || *validateV182 || *diagnoseMigrationState || *diagnoseV192V193Catalog || *diagnoseMigrationSequence) {
		log.Fatal("-validate-v206-transaction cannot be combined with other migration flags")
	}
	if *steps < 0 {
		log.Fatal("-steps must be zero or a positive integer")
	}
	if (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *validateV181 || *validateV182 || *diagnoseV192V193Catalog || *diagnoseMigrationSequence) && *steps != 0 {
		log.Fatal("dirty recovery flags cannot be combined with -steps")
	}
	if (*validateV181 && (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *diagnoseMigrationState || *diagnoseV192V193Catalog || *diagnoseMigrationSequence || *validateV182)) || (*validateV182 && (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *diagnoseMigrationState || *diagnoseV192V193Catalog || *diagnoseMigrationSequence)) || (*diagnoseMigrationState && (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *diagnoseV192V193Catalog || *diagnoseMigrationSequence)) || (*diagnoseV192V193Catalog && (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *diagnoseMigrationState || *diagnoseMigrationSequence)) || (*diagnoseMigrationSequence && (*recoverV169Dirty || *recoverV181Dirty || *recoverV192Dirty || *recoverV199Dirty || *recoverV206Dirty || *recoverV207Dirty || *diagnoseMigrationState || *diagnoseV192V193Catalog)) {
		log.Fatal("V181 validation, diagnostics, and dirty recovery flags cannot be combined")
	}
	if (*recoverV169Dirty && *recoverV181Dirty) || (*recoverV169Dirty && *recoverV192Dirty) || (*recoverV169Dirty && *recoverV199Dirty) || (*recoverV169Dirty && *recoverV206Dirty) || (*recoverV181Dirty && *recoverV192Dirty) || (*recoverV181Dirty && *recoverV199Dirty) || (*recoverV181Dirty && *recoverV206Dirty) || (*recoverV192Dirty && *recoverV199Dirty) || (*recoverV192Dirty && *recoverV206Dirty) || (*recoverV199Dirty && *recoverV206Dirty) || (*recoverV169Dirty && *recoverV207Dirty) || (*recoverV181Dirty && *recoverV207Dirty) || (*recoverV192Dirty && *recoverV207Dirty) || (*recoverV199Dirty && *recoverV207Dirty) || (*recoverV206Dirty && *recoverV207Dirty) {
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

	if *diagnoseMigrationSequence {
		driver, openErr := source.Open(sourceURL)
		if openErr != nil {
			log.Fatal("Could not open migration source for sequence diagnostic: ", openErr)
		}
		defer driver.Close()
		first, firstErr := driver.First()
		if firstErr != nil {
			log.Fatal("Could not read first migration version: ", firstErr)
		}
		fmt.Fprintf(os.Stdout, "Migration source: %s first_version=%d\n", sourceURL, first)
		version := first
		for count := 0; count < 1000; count++ {
			if version >= 180 {
				fmt.Fprintf(os.Stdout, "Migration source version: %d\n", version)
			}
			next, nextErr := driver.Next(version)
			if nextErr != nil {
				if version < 191 {
					log.Fatal("Migration source ended before version 191: ", nextErr)
				}
				fmt.Fprintf(os.Stdout, "Migration source next after %d: unavailable (%v)\n", version, nextErr)
				break
			}
			if version == 191 {
				fmt.Fprintf(os.Stdout, "Migration source next after 191: %d\n", next)
			}
			if next <= version {
				log.Fatalf("Migration source sequence is not increasing: current=%d next=%d", version, next)
			}
			version = next
		}
		return
	}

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


	if *recoverV206Dirty {
		if err := recoverV206DirtyMarker(cfg, dbURL, m); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *recoverV207Dirty {
		if err := recoverV207DirtyMarker(cfg, dbURL, m); err != nil {
			log.Fatal(err)
		}
		return
	}

	if *validateV206 {
		if err := validateV206Transaction(cfg, dbURL, m); err != nil {
			log.Fatal(err)
		}
		fmt.Fprintln(os.Stdout, "V206 SQL validation passed inside a rollback-only transaction; database and migration state remain unchanged")
		return
	}

	if *validateV182 {
		if err := validateV182Transaction(cfg, dbURL, m); err != nil {
			log.Fatal(err)
		}
		fmt.Fprintln(os.Stdout, "V182 SQL validation passed inside a rollback-only transaction; database and migration state remain unchanged")
		return
	}

	if *validateV181 {
		if err := validateV181Transaction(cfg, dbURL, m); err != nil {
			log.Fatal(err)
		}
		fmt.Fprintln(os.Stdout, "V181 SQL validation passed inside a rollback-only transaction; database and migration state remain unchanged")
		return
	}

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


	if *diagnoseV192V193Catalog {
		db, openErr := sql.Open("postgres", dbURL.String())
		if openErr != nil {
			log.Fatal("Could not open V192/V193 catalog diagnostic connection: ", openErr)
		}
		defer db.Close()

		var databaseName, currentUser, sessionUser string
		var version int64
		var dirty bool
		if err := db.QueryRow(`
			SELECT current_database(), current_user, session_user, version, dirty
			  FROM public.schema_migrations
		`).Scan(&databaseName, &currentUser, &sessionUser, &version, &dirty); err != nil {
			log.Fatal("Could not read V192/V193 migration state: ", err)
		}
		fmt.Fprintf(os.Stdout, "V192/V193 catalog state: database=%s current_user=%s session_user=%s version=%d dirty=%t\n",
			databaseName, currentUser, sessionUser, version, dirty)

		rows, queryErr := db.Query(`
			SELECT expected.signature,
			       p.oid IS NOT NULL AS function_exists,
			       COALESCE(position('is_timetable_published_edit_workspace_child' IN pg_catalog.pg_get_functiondef(p.oid)) > 0, false) AS workspace_child_guard_present,
			       COALESCE(p.prosecdef, false) AS security_definer,
			       COALESCE(pg_catalog.pg_get_userbyid(p.proowner), '') AS function_owner,
			       COALESCE(array_to_string(p.proconfig, ','), '') AS function_config
			  FROM (VALUES
			    ('public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)'),
			    ('public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)'),
			    ('public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)'),
			    ('public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)')
			  ) AS expected(signature)
			  LEFT JOIN pg_catalog.pg_proc p ON p.oid=to_regprocedure(expected.signature)
			 ORDER BY expected.signature
		`)
		if queryErr != nil {
			log.Fatal("Could not inspect V192 writer functions: ", queryErr)
		}
		defer rows.Close()
		for rows.Next() {
			var signature, owner, functionConfig string
			var exists, guardPresent, securityDefiner bool
			if err := rows.Scan(&signature, &exists, &guardPresent, &securityDefiner, &owner, &functionConfig); err != nil {
				log.Fatal("Could not read V192 writer catalog row: ", err)
			}
			fmt.Fprintf(os.Stdout, "V192 function: %s exists=%t workspace_child_guard=%t security_definer=%t owner=%s config=%s\n",
				signature, exists, guardPresent, securityDefiner, owner, functionConfig)
		}
		if err := rows.Err(); err != nil {
			log.Fatal("Could not finish reading V192 writer catalog rows: ", err)
		}

		var v193Exists, runtimeExecute, publisherExecute, runtimeTableSelect, publisherTableSelect bool
		if err := db.QueryRow(`
			SELECT to_regprocedure('public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)') IS NOT NULL,
			       COALESCE(has_function_privilege('school_runtime',to_regprocedure('public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)'),'EXECUTE'),false),
			       COALESCE(has_function_privilege('school_timetable_publisher',to_regprocedure('public.has_active_timetable_published_edit_workspace_source(bigint,bigint,bigint)'),'EXECUTE'),false),
			       has_table_privilege('school_runtime','public.timetable_published_edit_workspaces','SELECT'),
			       has_table_privilege('school_timetable_publisher','public.timetable_published_edit_workspaces','SELECT')
		`).Scan(&v193Exists, &runtimeExecute, &publisherExecute, &runtimeTableSelect, &publisherTableSelect); err != nil {
			log.Fatal("Could not inspect V193 catalog object: ", err)
		}
		fmt.Fprintf(os.Stdout, "V193 function: exists=%t runtime_execute=%t publisher_execute=%t runtime_table_select=%t publisher_table_select=%t\n",
			v193Exists, runtimeExecute, publisherExecute, runtimeTableSelect, publisherTableSelect)
		return
	}


	if *recoverV199Dirty {
		host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
		if cfg.DBName != "school_management" || cfg.DBPort != "5432" || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
			log.Fatal("-recover-v199-dirty is restricted to local school_management on port 5432")
		}
		if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
			log.Fatal("-recover-v199-dirty requires DB_MIGRATION_ROLE=school_owner")
		}
		verifyDB, openErr := sql.Open("postgres", dbURL.String())
		if openErr != nil {
			log.Fatal("Could not open V199 recovery verification connection: ", openErr)
		}
		defer verifyDB.Close()

		var databaseName, currentUser, sessionUser, serverAddress string
		var directVersion int64
		var directDirty bool
		directErr := verifyDB.QueryRow(`
			SELECT current_database(), current_user, session_user,
			       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
			  FROM public.schema_migrations
		`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &directVersion, &directDirty)
		if directErr != nil {
			log.Fatal("Could not read direct V199 recovery state: ", directErr)
		}
		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			log.Fatal("Could not inspect V199 migration state: ", versionErr)
		}
		fmt.Fprintf(os.Stdout, "V199 recovery state: database=%s current_user=%s session_user=%s server=%s direct_sql=%d/%t golang_migrate=%d/%t\n",
			databaseName, currentUser, sessionUser, serverAddress, directVersion, directDirty, version, dirty)
		if databaseName != "school_management" || currentUser != "school_owner" || sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" {
			log.Fatal("V199 recovery refused: unexpected database or connection identity; no changes made")
		}
		if directVersion != int64(version) || directDirty != dirty || version != 199 || !dirty {
			log.Fatal("V199 recovery refused: expected matching migration state 199/dirty=true; no changes made")
		}
		var safe bool
		verifyErr := verifyDB.QueryRow(`
			SELECT
			  to_regclass('public.timetable_published_edit_workspaces') IS NOT NULL
			  AND to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NOT NULL
			  AND to_regprocedure('public.list_timetable_versions(bigint,bigint)') IS NOT NULL
			  AND NOT EXISTS (
			    SELECT 1 FROM public.timetable_published_edit_workspaces
			     WHERE state='applied'
			  )
			  AND position(
			    'state<>''applied''' IN pg_catalog.regexp_replace(
			      pg_catalog.pg_get_functiondef('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)'::regprocedure),
			      '[[:space:]]+', '', 'g'
			    )
			  )=0
			  AND position(
			    'w.state<>''applied''' IN pg_catalog.regexp_replace(
			      pg_catalog.pg_get_functiondef('public.list_timetable_versions(bigint,bigint)'::regprocedure),
			      '[[:space:]]+', '', 'g'
			    )
			  )=0
			  AND COALESCE(obj_description('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)'::regprocedure,'pg_proc'),'') NOT LIKE '%After atomic Apply%'
		`).Scan(&safe)
		if verifyErr != nil {
			log.Fatal("Could not verify V199 rollback state: ", verifyErr)
		}
		if !safe {
			log.Fatal("V199 recovery refused: workspace table, original function definitions, or no-applied-child condition could not be verified; no changes made")
		}
		if forceErr := m.Force(198); forceErr != nil {
			log.Fatal("Could not reset verified V199 dirty marker to version 198: ", forceErr)
		}
		fmt.Fprintln(os.Stdout, "Verified V199 function changes are absent and no applied workspace children exist; local dirty marker reset to version 198. No migration SQL was executed.")
		return
	}

	if *recoverV192Dirty {
		host := strings.ToLower(strings.TrimSpace(cfg.DBHost))
		if cfg.DBName != "school_management" || cfg.DBPort != "5432" || (host != "127.0.0.1" && host != "localhost" && host != "::1") {
			log.Fatal("-recover-v192-dirty is restricted to local school_management on port 5432")
		}
		if strings.TrimSpace(os.Getenv("DB_MIGRATION_ROLE")) != "school_owner" {
			log.Fatal("-recover-v192-dirty requires DB_MIGRATION_ROLE=school_owner")
		}
		verifyDB, openErr := sql.Open("postgres", dbURL.String())
		if openErr != nil {
			log.Fatal("Could not open V192 recovery verification connection: ", openErr)
		}
		defer verifyDB.Close()

		var databaseName, currentUser, sessionUser, serverAddress string
		var directVersion int64
		var directDirty bool
		directErr := verifyDB.QueryRow(`
			SELECT current_database(), current_user, session_user,
			       COALESCE(inet_server_addr()::text, 'local-socket'), version, dirty
			  FROM public.schema_migrations
		`).Scan(&databaseName, &currentUser, &sessionUser, &serverAddress, &directVersion, &directDirty)
		if directErr != nil {
			log.Fatal("Could not read direct V192 recovery state: ", directErr)
		}
		version, dirty, versionErr := m.Version()
		if versionErr != nil {
			log.Fatal("Could not inspect V192 migration state: ", versionErr)
		}
		fmt.Fprintf(os.Stdout, "V192 recovery state: database=%s current_user=%s session_user=%s server=%s direct_sql=%d/%t golang_migrate=%d/%t\n",
			databaseName, currentUser, sessionUser, serverAddress, directVersion, directDirty, version, dirty)
		if databaseName != "school_management" || currentUser != "school_owner" || sessionUser != cfg.DBUser || serverAddress != "127.0.0.1/32" {
			log.Fatal("V192 recovery refused: unexpected database or connection identity; no changes made")
		}
		if directVersion != int64(version) || directDirty != dirty || version != 192 || !dirty {
			log.Fatal("V192 recovery refused: expected matching migration state 192/dirty=true; no changes made")
		}
		var safe bool
		verifyErr := verifyDB.QueryRow(`
			SELECT
			  to_regprocedure('public.is_timetable_published_edit_workspace_child(bigint,bigint,bigint)') IS NOT NULL
			  AND (
			    SELECT count(*)=4
			      FROM pg_catalog.pg_proc p
			     WHERE p.oid IN (
			       to_regprocedure('public.update_timetable_version_draft(bigint,bigint,bigint,bigint,text,bigint,text,smallint,integer,text)'),
			       to_regprocedure('public.create_timetable_timing_set(bigint,bigint,bigint,bigint,text,integer)'),
			       to_regprocedure('public.update_timetable_timing_set(bigint,bigint,bigint,bigint,bigint,text,integer)'),
			       to_regprocedure('public.set_timetable_version_weekday(bigint,bigint,bigint,bigint,smallint,text,bigint)')
			     )
			       AND p.prosecdef
			       AND pg_catalog.pg_get_userbyid(p.proowner)='school_owner'
			       AND COALESCE(array_to_string(p.proconfig,','),'') LIKE '%search_path=pg_catalog, public%'
			       AND position('is_timetable_published_edit_workspace_child' IN pg_catalog.pg_get_functiondef(p.oid))=0
			  )
		`).Scan(&safe)
		if verifyErr != nil {
			log.Fatal("Could not verify V192 rollback state: ", verifyErr)
		}
		if !safe {
			log.Fatal("V192 recovery refused: all four original SECURITY DEFINER functions were not verified unpatched; no changes made")
		}
		if forceErr := m.Force(191); forceErr != nil {
			log.Fatal("Could not reset verified V192 dirty marker to version 191: ", forceErr)
		}
		fmt.Fprintln(os.Stdout, "Verified all four V192 function patches are absent; local dirty marker reset to version 191. No migration SQL was executed.")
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
		fmt.Fprintf(os.Stdout, "V181 recovery state: database=%s current_user=%s session_user=%s server=%s schema=%s search_path=%s direct_sql=%d/%t golang_migrate=%d/%t\n", databaseName, currentUser, sessionUser, serverAddress, schemaName, searchPath, directVersion, directDirty, version, dirty)
		if directVersion != int64(version) || directDirty != dirty {
			log.Fatal("V181 recovery refused: direct SQL and golang-migrate report different states; no changes made")
		}
		if version != 181 || !dirty {
			log.Fatalf("V181 recovery refused: expected version=181 dirty=true, found version=%d dirty=%t", version, dirty)
		}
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
		startVersion, startDirty, versionErr := m.Version()
		if versionErr != nil {
			log.Fatal("Could not inspect migration state before bounded migration: ", versionErr)
		}
		if startDirty {
			log.Fatalf("Bounded migration refused: database is dirty at version %d", startVersion)
		}
		stepSource, sourceErr := source.Open(sourceURL)
		if sourceErr != nil {
			log.Fatal("Could not open migration source for bounded-step verification: ", sourceErr)
		}
		expectedVersion := startVersion
		for i := 0; i < *steps; i++ {
			nextVersion, nextErr := stepSource.Next(expectedVersion)
			if nextErr != nil {
				_ = stepSource.Close()
				log.Fatalf("Could not determine expected migration step %d from version %d: %v", i+1, expectedVersion, nextErr)
			}
			expectedVersion = nextVersion
		}
		if closeErr := stepSource.Close(); closeErr != nil {
			log.Fatal("Could not close bounded-step migration source: ", closeErr)
		}
		fmt.Fprintf(os.Stdout, "Bounded migration preflight: start=%d requested_steps=%d expected_end=%d\n", startVersion, *steps, expectedVersion)
		err = m.Steps(*steps)
		if err == nil || err == migrate.ErrNoChange {
			actualVersion, actualDirty, actualErr := m.Version()
			if actualErr != nil {
				log.Fatal("Could not verify migration state after bounded migration: ", actualErr)
			}
			fmt.Fprintf(os.Stdout, "Bounded migration result: version=%d dirty=%t\n", actualVersion, actualDirty)
			if actualDirty || actualVersion != expectedVersion {
				log.Fatalf("Bounded migration step-count mismatch: expected version=%d dirty=false, found version=%d dirty=%t", expectedVersion, actualVersion, actualDirty)
			}
		}
	} else {
		err = m.Up()
	}
	if err != nil && err != migrate.ErrNoChange {
		log.Fatal("Migration failed: ", err)
	}

	fmt.Fprintln(os.Stdout, "Database migrations completed successfully")
}
