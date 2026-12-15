package repository

import "testing"

func TestTimetableV120PeriodNumberAndOverlapAreScopedToTimingSetPostgresIntegration(t *testing.T) {
  fixture := newStaffLeaveIntegrationFixture(t)
  ctx := fixture.ctx

  var versionA, versionB, timingA, timingB int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_versions
      (school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status)
    VALUES($1,$2,'school_default','all_week',127,'V120 Summer',1,'draft')
    RETURNING id`, fixture.schoolID, fixture.academicYearID).Scan(&versionA); err != nil {
    t.Fatalf("create Summer version: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_versions
      (school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status)
    VALUES($1,$2,'school_default','all_week',127,'V120 Winter',2,'draft')
    RETURNING id`, fixture.schoolID, fixture.academicYearID).Scan(&versionB); err != nil {
    t.Fatalf("create Winter version: %v", err)
  }
  for _, item := range []struct {
    versionID int64
    name string
    dest *int64
  }{
    {versionA, "Summer timing", &timingA},
    {versionB, "Winter timing", &timingB},
  } {
    if err := fixture.pool.QueryRow(ctx, `
      INSERT INTO public.timetable_timing_sets
        (school_id,academic_year_id,timetable_version_id,name,sort_order)
      VALUES($1,$2,$3,$4,1) RETURNING id`,
      fixture.schoolID, fixture.academicYearID, item.versionID, item.name).Scan(item.dest); err != nil {
      t.Fatalf("create %s: %v", item.name, err)
    }
  }

  // Different versions/timing sets may reuse both period numbers and clock
  // ranges. The old V26 academic-year-wide constraint must not reject this.
  var summerP1, winterP1 int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Summer P1',TIME '09:00',TIME '09:40')
    RETURNING id`, fixture.schoolID, fixture.academicYearID, timingA).Scan(&summerP1); err != nil {
    t.Fatalf("create Summer P1: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Winter P1',TIME '09:00',TIME '09:40')
    RETURNING id`, fixture.schoolID, fixture.academicYearID, timingB).Scan(&winterP1); err != nil {
    t.Fatalf("create same-number overlapping Winter P1 in another timing set: %v", err)
  }
  if summerP1 == winterP1 { t.Fatal("different timing sets unexpectedly shared a period ID") }

  // Adjacent half-open periods are valid within one timing set.
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,2,'Summer P2',TIME '09:40',TIME '10:20')`,
    fixture.schoolID, fixture.academicYearID, timingA); err != nil {
    t.Fatalf("adjacent Summer period should be accepted: %v", err)
  }

  // Overlap within the same timing set remains forbidden.
  _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,3,'Overlapping Summer P3',TIME '10:00',TIME '10:40')`,
    fixture.schoolID, fixture.academicYearID, timingA)
  requirePostgresSQLState(t, err, "23514")

  // Period numbering is unique within one timing set even when clock ranges
  // would otherwise be valid.
  _, err = fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Duplicate Summer P1 number',TIME '10:30',TIME '11:00')`,
    fixture.schoolID, fixture.academicYearID, timingA)
  requirePostgresSQLState(t, err, "23505")

  // Moving an existing period into a timing set must run the same overlap
  // predicate; timing_set_id is part of the trigger's UPDATE OF list.
  _, err = fixture.pool.Exec(ctx, `
    UPDATE public.timetable_periods SET timing_set_id=$1 WHERE id=$2`,
    timingA, winterP1)
  requirePostgresSQLState(t, err, "23514")

  // Legacy rows with NULL timing_set_id still form one AY-wide catalogue.
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,1,'Legacy P1',TIME '12:00',TIME '12:40')`,
    fixture.schoolID, fixture.academicYearID); err != nil {
    t.Fatalf("create legacy P1: %v", err)
  }
  _, err = fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,2,'Overlapping legacy P2',TIME '12:30',TIME '13:10')`,
    fixture.schoolID, fixture.academicYearID)
  requirePostgresSQLState(t, err, "23514")
}
