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
// temporarily grants one DML operation to the disposable school_runtime role,
// then proves V117 rejects the direct write without the repository mutex and
// permits the same write after the mutex has been acquired.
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
	defer func() {
		_, _ = setupPool.Exec(context.Background(), `DELETE FROM timetable_versions WHERE school_id=$1 AND academic_year_id=$2`, schoolID, yearID)
		_, _ = setupPool.Exec(context.Background(), `DELETE FROM academic_years WHERE school_id=$1 AND id=$2`, schoolID, yearID)
	}()

	if _, err := setupPool.Exec(ctx, `GRANT SELECT,INSERT ON TABLE public.timetable_versions TO school_runtime`); err != nil {
		t.Fatalf("grant temporary version insert probe: %v", err)
	}
	if _, err := setupPool.Exec(ctx, `GRANT USAGE,SELECT ON SEQUENCE public.timetable_versions_id_seq TO school_runtime`); err != nil {
		t.Fatalf("grant temporary version identity sequence probe: %v", err)
	}
	defer func() {
		_, _ = setupPool.Exec(context.Background(), `REVOKE INSERT ON TABLE public.timetable_versions FROM school_runtime`)
		_, _ = setupPool.Exec(context.Background(), `REVOKE ALL ON SEQUENCE public.timetable_versions_id_seq FROM school_runtime`)
	}()

	runtimePool := newStaffSubstitutionRuntimePool(t, runtimeUser, runtimePassword)
	defer runtimePool.Close()

	insertDraft := func(db repositoryDB) (int64, error) {
		var id int64
		err := db.QueryRow(ctx, `
			INSERT INTO public.timetable_versions
				(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,priority,name,revision_number,status,created_by_principal_id)
			VALUES($1,$2,'school_default','all_week',127,0,'Runtime mutex probe',1,'draft',$3)
			RETURNING id`, schoolID, yearID, actorID).Scan(&id)
		return id, err
	}

	_, err := insertDraft(runtimePool)
	requirePostgresSQLState(t, err, "55000")

	tx, err := runtimePool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin positive runtime mutex transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(context.Background()) }()
	if err := lockSchoolScheduleWrite(ctx, tx, schoolID); err != nil {
		t.Fatalf("acquire school schedule mutex as runtime: %v", err)
	}
	versionID, err := insertDraft(tx)
	if err != nil {
		t.Fatalf("runtime draft insert with schedule mutex: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit runtime draft insert with schedule mutex: %v", err)
	}
	if versionID <= 0 {
		t.Fatal("runtime draft insert did not return a version ID")
	}
}
