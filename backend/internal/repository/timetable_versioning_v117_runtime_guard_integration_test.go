package repository

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

// TestTimetableVersionRuntimeWriteRequiresScheduleMutexPostgresIntegration
// temporarily grants DML on the six guarded relations to the disposable
// school_runtime role, then proves every direct write is rejected unless the
// common repository mutex is already held.
func TestTimetableVersionRuntimeWriteRequiresScheduleMutexPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	runtimeUser := strings.TrimSpace(os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_USER"))
	runtimePassword := os.Getenv("STAFF_SUBSTITUTION_RUNTIME_DB_PASSWORD")
	if runtimeUser != "school_runtime" || runtimePassword == "" {
		t.Skip("V117 runtime mutex proof requires disposable school_runtime credentials")
	}

	_, setupPool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var schoolID, actorID int64
	if err := setupPool.QueryRow(ctx, `SELECT school_id,principal_id FROM users WHERE id=$1`, userID).Scan(&schoolID, &actorID); err != nil {
		t.Fatalf("load disposable school and actor: %v", err)
	}
	var yearID int64
	yearName := fmt.Sprintf("V117 Runtime Guard %d", time.Now().UnixNano())
	if err := setupPool.QueryRow(ctx, `
		INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2095-04-01',DATE '2096-03-31','planned')
		RETURNING id`, schoolID, yearName).Scan(&yearID); err != nil {
		t.Fatalf("create disposable academic year: %v", err)
	}

	var seedVersionID int64
	if err := setupPool.QueryRow(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,priority,name,revision_number,status,created_by_principal_id,updated_by_principal_id,start_date,end_date)
		VALUES($1,$2,'school_default','all_week',127,0,'V117 guard seed',2,'draft',$3,$3,DATE '2095-04-01',DATE '2096-03-31')
		RETURNING id`, schoolID, yearID, actorID).Scan(&seedVersionID); err != nil {
		t.Fatalf("seed draft version for direct-write probes: %v", err)
	}
	var seedTimingSetID int64
	if err := setupPool.QueryRow(ctx, `
		INSERT INTO public.timetable_timing_sets
			(school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
		VALUES($1,$2,$3,'V117 guard timing',1,$4)
		RETURNING id`, schoolID, yearID, seedVersionID, actorID).Scan(&seedTimingSetID); err != nil {
		t.Fatalf("seed timing set for direct-write probes: %v", err)
	}
	defer func() {
		cleanup := context.Background()
		_, _ = setupPool.Exec(cleanup, `DELETE FROM timetable_version_weekdays WHERE school_id=$1 AND academic_year_id=$2`, schoolID, yearID)
		_, _ = setupPool.Exec(cleanup, `DELETE FROM timetable_timing_sets WHERE school_id=$1 AND academic_year_id=$2`, schoolID, yearID)
		_, _ = setupPool.Exec(cleanup, `DELETE FROM timetable_versions WHERE school_id=$1 AND academic_year_id=$2`, schoolID, yearID)
		_, _ = setupPool.Exec(cleanup, `DELETE FROM academic_years WHERE school_id=$1 AND id=$2`, schoolID, yearID)
	}()

	grantTables := []string{
		"timetable_versions", "timetable_timing_sets", "timetable_version_weekdays",
		"timetable_publications", "timetable_periods", "timetable_entries",
	}
	for _, table := range grantTables {
		if _, err := setupPool.Exec(ctx, `GRANT INSERT ON TABLE public.`+table+` TO school_runtime`); err != nil {
			t.Fatalf("grant temporary %s insert probe: %v", table, err)
		}
	}
	grantSequences := []string{
		"timetable_versions_id_seq", "timetable_timing_sets_id_seq",
		"timetable_publications_id_seq", "timetable_periods_id_seq", "timetable_entries_id_seq",
	}
	for _, sequence := range grantSequences {
		if _, err := setupPool.Exec(ctx, `GRANT USAGE ON SEQUENCE public.`+sequence+` TO school_runtime`); err != nil {
			t.Fatalf("grant temporary %s identity probe: %v", sequence, err)
		}
	}
	defer func() {
		cleanup := context.Background()
		for _, table := range grantTables {
			_, _ = setupPool.Exec(cleanup, `REVOKE INSERT ON TABLE public.`+table+` FROM school_runtime`)
		}
		for _, sequence := range grantSequences {
			_, _ = setupPool.Exec(cleanup, `REVOKE ALL ON SEQUENCE public.`+sequence+` FROM school_runtime`)
		}
	}()

	runtimePool := newStaffSubstitutionRuntimePool(t, runtimeUser, runtimePassword)
	defer runtimePool.Close()

	probes := []struct {
		name string
		run  func() error
	}{
		{"timetable_versions", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_versions
					(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,priority,name,revision_number,status,created_by_principal_id,updated_by_principal_id,start_date,end_date)
				VALUES($1,$2,'school_default','all_week',127,0,'Direct runtime version',3,'draft',$3,$3,DATE '2095-04-01',DATE '2096-03-31')`,
				schoolID, yearID, actorID)
			return err
		}},
		{"timetable_timing_sets", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_timing_sets
					(school_id,academic_year_id,timetable_version_id,name,sort_order)
				VALUES($1,$2,$3,'Direct runtime timing',2)`,
				schoolID, yearID, seedVersionID)
			return err
		}},
		{"timetable_version_weekdays", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_version_weekdays
					(school_id,academic_year_id,timetable_version_id,iso_weekday,day_state)
				VALUES($1,$2,$3,1,'non_working')`, schoolID, yearID, seedVersionID)
			return err
		}},
		{"timetable_publications", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_publications
					(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,priority,
					 timetable_version_id,effective_from,published_by_principal_id,reason)
				VALUES($1,$2,'school_default','all_week',127,0,$3,DATE '2095-04-01',$4,'Direct runtime publication')`,
				schoolID, yearID, seedVersionID, actorID)
			return err
		}},
		{"timetable_periods", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_periods(school_id,academic_year_id)
				VALUES($1,$2)`, schoolID, yearID)
			return err
		}},
		{"timetable_entries", func() error {
			_, err := runtimePool.Exec(ctx, `
				INSERT INTO public.timetable_entries(school_id,academic_year_id)
				VALUES($1,$2)`, schoolID, yearID)
			return err
		}},
	}
	for _, probe := range probes {
		t.Run(probe.name, func(t *testing.T) {
			requirePostgresSQLState(t, probe.run(), "55000")
		})
	}

	tx, err := runtimePool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin positive runtime mutex transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := lockSchoolScheduleWrite(ctx, tx, schoolID); err != nil {
		t.Fatalf("acquire school schedule mutex as runtime: %v", err)
	}
	var versionID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM public.create_timetable_version_draft(
			$1,$2,$3,'school_default',NULL::BIGINT,'all_week',127::SMALLINT,0,
			'Runtime mutex probe',DATE '2095-04-01',DATE '2096-03-31',FALSE
		)`,
		actorID, schoolID, yearID).Scan(&versionID); err != nil {
		t.Fatalf("runtime draft create through guarded function with mutex: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit runtime draft insert with schedule mutex: %v", err)
	}
	if versionID <= 0 {
		t.Fatal("runtime draft insert did not return a version ID")
	}
	var visibleVersions int
	if err := runtimePool.QueryRow(ctx, `SELECT count(*) FROM public.list_timetable_versions($1,$2)`, schoolID, yearID).Scan(&visibleVersions); err != nil {
		t.Fatalf("list timetable versions through restricted read function: %v", err)
	}
	if visibleVersions != 2 {
		t.Fatalf("restricted version list returned %d rows, want seed and created draft", visibleVersions)
	}
}
