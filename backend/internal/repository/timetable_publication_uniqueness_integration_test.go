package repository

import "testing"

func TestTimetablePublicationVersionAllowsRepublishOnlyThroughLifecycleAfterWithdrawalPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)

	var legacyUniqueIndexExists bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT EXISTS (
			SELECT 1 FROM pg_catalog.pg_indexes
			 WHERE schemaname='public'
			   AND tablename='timetable_publications'
			   AND indexname='ux_timetable_publications_version_once'
		)
	`).Scan(&legacyUniqueIndexExists); err != nil {
		t.Fatalf("inspect legacy one-publication-per-version index: %v", err)
	}
	if legacyUniqueIndexExists {
		t.Fatal("same-record publication episodes remain blocked by the legacy one-publication-per-version index")
	}

	var publisherCanAppend, runtimeCanAppend bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  has_function_privilege(
		    'school_timetable_publisher',
		    'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)',
		    'EXECUTE'
		  ),
		  has_function_privilege(
		    'school_runtime',
		    'public.publish_timetable_version_with_lifecycle(bigint,bigint,bigint,bigint,date,text,bigint,text,bytea,bytea,timestamp with time zone,bytea)',
		    'EXECUTE'
		  )
	`).Scan(&publisherCanAppend, &runtimeCanAppend); err != nil {
		t.Fatalf("inspect signed publication lifecycle boundary: %v", err)
	}
	if !publisherCanAppend || runtimeCanAppend {
		t.Fatalf("signed publication wrapper ACL publisher=%t runtime=%t; want true and false", publisherCanAppend, runtimeCanAppend)
	}
}
