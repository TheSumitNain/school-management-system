package repository

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func requirePostgresSQLState(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected PostgreSQL SQLSTATE %s, got nil", want)
	}
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		t.Fatalf("expected PostgreSQL error SQLSTATE %s, got %T: %v", want, err, err)
	}
	if pgErr.Code != want {
		t.Fatalf("PostgreSQL SQLSTATE=%s, want %s; message=%s", pgErr.Code, want, pgErr.Message)
	}
}

// TestTimetableVersioningV116FoundationPostgresIntegration proves that the
// additive version/timing/publication schema is tenant-scoped, supports
// all-week and selected-weekday metadata, keeps legacy links nullable, and
// protects published versions and their timing/weekday/period content, and keeps the publication ledger append-only.
func TestTimetableVersioningV116FoundationPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx

	var versionID, timingSetID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			 priority,name,revision_number,status,created_by_principal_id,updated_by_principal_id,start_date,end_date,school_start_at,school_end_at)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,'Regular',1,'draft',$3,$3,
		       (SELECT starts_on FROM public.academic_years WHERE id=$2),
		       (SELECT ends_on FROM public.academic_years WHERE id=$2),TIME '08:30',TIME '14:00')
		RETURNING id`,
		fixture.schoolID, fixture.academicYearID, fixture.adminPrincipalID,
	).Scan(&versionID); err != nil {
		t.Fatalf("create all-week timetable version: %v", err)
	}

	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_timing_sets
			(school_id,academic_year_id,timetable_version_id,name,sort_order,created_by_principal_id)
		VALUES($1,$2,$3,'Regular Bells',1,$4)
		RETURNING id`,
		fixture.schoolID, fixture.academicYearID, versionID, fixture.adminPrincipalID,
	).Scan(&timingSetID); err != nil {
		t.Fatalf("create version-owned timing set: %v", err)
	}

	if _, err := fixture.pool.Exec(ctx, `
		INSERT INTO public.timetable_version_weekdays
			(school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id,updated_by_principal_id)
		SELECT $1,$2,$3,d,
		       CASE WHEN d=1 THEN 'working' ELSE 'non_working' END,
		       CASE WHEN d=1 THEN $4::bigint ELSE NULL END,
		       $5
		  FROM generate_series(1,7) AS d`,
		fixture.schoolID, fixture.academicYearID, versionID, timingSetID, fixture.adminPrincipalID,
	); err != nil {
		t.Fatalf("create explicit seven-day pattern: %v", err)
	}

	// The same timing-set identity can be attached to a legacy period without
	// changing its period ID or the existing V26 period uniqueness contract.
	var periodID int64
	if err := fixture.pool.QueryRow(ctx, `
		INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
		VALUES($1,$2,1,'Versioned Period','09:00','09:40',$3)
		RETURNING id`, fixture.schoolID, fixture.academicYearID, timingSetID,
	).Scan(&periodID); err != nil {
		t.Fatalf("attach period to version timing set: %v", err)
	}

	var publicationID int64
	if err:=fixture.pool.QueryRow(ctx,`
		INSERT INTO public.timetable_publications
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			 priority,timetable_version_id,effective_from,published_by_principal_id,reason)
		VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,
		       (SELECT starts_on FROM public.academic_years WHERE id=$2),$4,
		       'Initial versioning schema integration publication')
		RETURNING id
	`,fixture.schoolID,fixture.academicYearID,versionID,fixture.adminPrincipalID).Scan(&publicationID);err!=nil {
		t.Fatalf("append root all-week publication: %v",err)
	}
	if _,err:=fixture.pool.Exec(ctx,`
		INSERT INTO public.timetable_publication_school_lineage
			(publication_id,school_id,predecessor_publication_id,effective_from)
		SELECT $1,$2,NULL,ay.starts_on FROM public.academic_years ay WHERE ay.id=$3 AND ay.school_id=$2
	`,publicationID,fixture.schoolID,fixture.academicYearID);err!=nil {
		t.Fatalf("insert global publication lineage root: %v",err)
	}
	lifecycleTx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin publication lifecycle fixture: %v",err) }
	if err:=appendTimetablePublicationLifecycleFixture(ctx,lifecycleTx,fixture.schoolID,publicationID);err!=nil {
		_ = lifecycleTx.Rollback(ctx)
		t.Fatalf("append root publication lifecycle event: %v",err)
	}
	if err:=lifecycleTx.Commit(ctx);err!=nil { t.Fatalf("commit publication lifecycle fixture: %v",err) }

	var attachedTimingSetID int64
	if err := fixture.pool.QueryRow(ctx,
		`SELECT timing_set_id FROM public.timetable_periods WHERE id=$1 AND school_id=$2`,
		periodID, fixture.schoolID,
	).Scan(&attachedTimingSetID); err != nil {
		t.Fatalf("read period timing-set link: %v", err)
	}
	if attachedTimingSetID != timingSetID {
		t.Fatalf("period timing_set_id=%d, want %d", attachedTimingSetID, timingSetID)
	}

	if _, err := fixture.pool.Exec(ctx, `
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$2,updated_at=statement_timestamp()
		 WHERE id=$1 AND school_id=$3`, versionID, fixture.adminPrincipalID, fixture.schoolID); err != nil {
		t.Fatalf("publish version after publication ledger insert: %v", err)
	}


	var periodNullable, entryNullable string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT
			(SELECT is_nullable FROM information_schema.columns
			  WHERE table_schema='public' AND table_name='timetable_periods' AND column_name='timing_set_id'),
			(SELECT is_nullable FROM information_schema.columns
			  WHERE table_schema='public' AND table_name='timetable_entries' AND column_name='timetable_version_id')`,
	).Scan(&periodNullable, &entryNullable); err != nil {
		t.Fatalf("inspect legacy link nullability: %v", err)
	}
	if periodNullable != "YES" || entryNullable != "YES" {
		t.Fatalf("legacy link columns must remain nullable; periods=%s entries=%s", periodNullable, entryNullable)
	}

	_, err := fixture.pool.Exec(ctx,
		`UPDATE public.timetable_versions SET name='Mutated' WHERE id=$1`, versionID)
	requirePostgresSQLState(t, err, "55000")
	_, err = fixture.pool.Exec(ctx,
		`UPDATE public.timetable_timing_sets SET name='Mutated' WHERE id=$1`, timingSetID)
	requirePostgresSQLState(t, err, "55000")
	_, err = fixture.pool.Exec(ctx,
		`UPDATE public.timetable_version_weekdays SET updated_at=statement_timestamp() WHERE timetable_version_id=$1 AND iso_weekday=1`, versionID)
	requirePostgresSQLState(t, err, "55000")
	_, err = fixture.pool.Exec(ctx,
		`UPDATE public.timetable_periods SET name='Mutated' WHERE id=$1`, periodID)
	requirePostgresSQLState(t, err, "55000")

	_, err = fixture.pool.Exec(ctx,
		`UPDATE public.timetable_publications SET reason='mutated' WHERE school_id=$1`,
		fixture.schoolID,
	)
	requirePostgresSQLState(t, err, "55000")
	_, err = fixture.pool.Exec(ctx,
		`DELETE FROM public.timetable_publications WHERE school_id=$1`,
		fixture.schoolID,
	)
	requirePostgresSQLState(t, err, "55000")

	_, err = fixture.pool.Exec(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number)
		VALUES($1,$2,'school_default','selected_weekdays',127,'Invalid all-seven selected scope',2)`,
		fixture.schoolID, fixture.academicYearID,
	)
	requirePostgresSQLState(t, err, "23514")

	// Independent selected-weekday and section-override versions are no longer
	// valid product state; the database rejects them at the version boundary.
	_,err=fixture.pool.Exec(ctx,`
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			 priority,name,revision_number,status,created_by_principal_id)
		VALUES($1,$2,'section_override',NULL,'all_week',127,0,'Blocked section override',2,'draft',$3)
	`,fixture.schoolID,fixture.academicYearID,fixture.adminPrincipalID)
	requirePostgresSQLState(t,err,"23514")
}
