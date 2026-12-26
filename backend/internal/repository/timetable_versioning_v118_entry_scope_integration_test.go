package repository

import (
	"testing"
)

func TestTimetableVersionedEntryMustMatchWeekdayTimingSetPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx := fixture.ctx
	tx, err := fixture.pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rollback-scoped version entry test: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var versionID, timingSetID, otherTimingSetID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_versions
			(school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status,
			 created_by_principal_id,updated_by_principal_id,start_date,end_date)
		VALUES($1,$2,'school_default','all_week',127,'V118 weekday timing test',1,'draft',
		       $3,$3,(SELECT starts_on FROM public.academic_years WHERE id=$2),
		       (SELECT ends_on FROM public.academic_years WHERE id=$2))
		RETURNING id`, fixture.schoolID, fixture.academicYearID, fixture.adminPrincipalID).Scan(&versionID); err != nil {
		t.Fatalf("create version: %v", err)
	}
	for _, item := range []struct {
		name string
		dest *int64
	}{
		{"configured weekday timing", &timingSetID},
		{"mismatched period timing", &otherTimingSetID},
	} {
		if err := tx.QueryRow(ctx, `
			INSERT INTO public.timetable_timing_sets(school_id,academic_year_id,timetable_version_id,name,sort_order)
			VALUES($1,$2,$3,$4,$5) RETURNING id`,
			fixture.schoolID, fixture.academicYearID, versionID, item.name, map[bool]int{true: 1, false: 2}[item.dest == &timingSetID],
		).Scan(item.dest); err != nil {
			t.Fatalf("create %s: %v", item.name, err)
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO public.timetable_version_weekdays
			(school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id)
		VALUES($1,$2,$3,1,'working',$4)`,
		fixture.schoolID, fixture.academicYearID, versionID, timingSetID); err != nil {
		t.Fatalf("configure Monday timing set: %v", err)
	}

	var firstPeriodID, secondPeriodID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
		VALUES($1,$2,101,'V118 Regular P1',TIME '22:00',TIME '22:30',$3)
		RETURNING id`, fixture.schoolID, fixture.academicYearID, timingSetID).Scan(&firstPeriodID); err != nil {
		t.Fatalf("create matching timing-set period: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		INSERT INTO public.timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at,timing_set_id)
		VALUES($1,$2,102,'V118 Other P1',TIME '22:40',TIME '23:10',$3)
		RETURNING id`, fixture.schoolID, fixture.academicYearID, otherTimingSetID).Scan(&secondPeriodID); err != nil {
		t.Fatalf("create other timing-set period: %v", err)
	}

	weekdaySavepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("begin invalid-weekday savepoint: %v", err)
	}
	_, weekdayErr := weekdaySavepoint.Exec(ctx, `
		INSERT INTO public.timetable_entries(school_id,academic_year_id,timetable_version_id,section_id,period_id,day_of_week)
		VALUES($1,$2,$3,1,$4,2)`, fixture.schoolID, fixture.academicYearID, versionID, firstPeriodID)
	if err := weekdaySavepoint.Rollback(ctx); err != nil {
		t.Fatalf("rollback invalid-weekday savepoint: %v", err)
	}
	requirePostgresSQLState(t, weekdayErr, "23514")

	timingSavepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("begin mismatched-timing-set savepoint: %v", err)
	}
	_, timingErr := timingSavepoint.Exec(ctx, `
		INSERT INTO public.timetable_entries(school_id,academic_year_id,timetable_version_id,section_id,period_id,day_of_week)
		VALUES($1,$2,$3,1,$4,1)`, fixture.schoolID, fixture.academicYearID, versionID, secondPeriodID)
	if err := timingSavepoint.Rollback(ctx); err != nil {
		t.Fatalf("rollback mismatched-timing-set savepoint: %v", err)
	}
	requirePostgresSQLState(t, timingErr, "23514")
}
