package repository

import "testing"

func TestTimetableV120PeriodNumberAndOverlapAreScopedToTimingSetPostgresIntegration(t *testing.T) {
  fixture := newStaffLeaveIntegrationFixture(t)
  ctx := fixture.ctx

  // Use an active Academic Year spanning today so the real V101/V115
  // assignment lifecycle guards accept the versioned entry fixture.
  var yearID int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
    VALUES($1,'V120 active test year',CURRENT_DATE - 30,CURRENT_DATE + 335,'active')
    RETURNING id`, fixture.schoolID).Scan(&yearID); err != nil {
    t.Fatalf("create active V120 Academic Year: %v", err)
  }

  var versionA, versionB, timingA, timingB int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_versions
      (school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status)
    VALUES($1,$2,'school_default','all_week',127,'V120 Summer',1,'draft')
    RETURNING id`, fixture.schoolID, yearID).Scan(&versionA); err != nil {
    t.Fatalf("create Summer version: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_versions
      (school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status)
    VALUES($1,$2,'school_default','all_week',127,'V120 Winter',2,'draft')
    RETURNING id`, fixture.schoolID, yearID).Scan(&versionB); err != nil {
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
      fixture.schoolID, yearID, item.versionID, item.name).Scan(item.dest); err != nil {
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
    RETURNING id`, fixture.schoolID, yearID, timingA).Scan(&summerP1); err != nil {
    t.Fatalf("create Summer P1: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Winter P1',TIME '09:00',TIME '09:40')
    RETURNING id`, fixture.schoolID, yearID, timingB).Scan(&winterP1); err != nil {
    t.Fatalf("create same-number overlapping Winter P1 in another timing set: %v", err)
  }
  if summerP1 == winterP1 { t.Fatal("different timing sets unexpectedly shared a period ID") }

  // Adjacent half-open periods are valid within one timing set.
  var summerP2 int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,2,'Summer P2',TIME '09:40',TIME '10:20')
    RETURNING id`,
    fixture.schoolID, yearID, timingA).Scan(&summerP2); err != nil {
    t.Fatalf("adjacent Summer period should be accepted: %v", err)
  }

  // Overlap within the same timing set remains forbidden.
  _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,3,'Overlapping Summer P3',TIME '10:00',TIME '10:40')`,
    fixture.schoolID, yearID, timingA)
  requirePostgresSQLState(t, err, "23514")

  // Period numbering is unique within one timing set even when clock ranges
  // would otherwise be valid.
  _, err = fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Duplicate Summer P1 number',TIME '10:30',TIME '11:00')`,
    fixture.schoolID, yearID, timingA)
  requirePostgresSQLState(t, err, "23505")

  // Create one valid versioned allocation so the period's timing-set
  // ownership cannot later be changed underneath the allocation.
  var classID, sectionID, subjectID, teacherID, assignmentID int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.classes(school_id,name) VALUES($1,'V120 Class') RETURNING id`,
    fixture.schoolID).Scan(&classID); err != nil {
    t.Fatalf("create V120 class: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.sections(school_id,academic_year_id,class_id,name)
    VALUES($1,$2,$3,'A') RETURNING id`,
    fixture.schoolID, yearID, classID).Scan(&sectionID); err != nil {
    t.Fatalf("create V120 section: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.subjects(school_id,name) VALUES($1,'V120 Subject') RETURNING id`,
    fixture.schoolID).Scan(&subjectID); err != nil {
    t.Fatalf("create V120 subject: %v", err)
  }
  var teacherRoleID int64
  if err := fixture.pool.QueryRow(ctx, `
    SELECT id FROM public.roles
     WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
       AND role_key='teacher' AND is_system=TRUE`, fixture.schoolID).Scan(&teacherRoleID); err != nil {
    t.Fatalf("load Teacher role: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.users(school_id,username,password_hash,status)
    VALUES($1,'v120-period-teacher','integration-password-hash','active')
    RETURNING principal_id`, fixture.schoolID).Scan(&teacherID); err != nil {
    t.Fatalf("create V120 teacher: %v", err)
  }
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
    VALUES($1,$2,'V120-TEACHER','V120 Teacher','Teacher','9876543298','teaching')`,
    teacherID, fixture.schoolID); err != nil {
    t.Fatalf("create V120 teacher profile: %v", err)
  }
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.principal_roles(principal_id,role_id,assigned_by)
    VALUES($1,$2,$3)`, teacherID, teacherRoleID, fixture.adminPrincipalID); err != nil {
    t.Fatalf("assign Teacher role: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.teacher_subject_assignments
      (school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
    VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
    fixture.schoolID, yearID, sectionID, subjectID, teacherID, fixture.adminPrincipalID).Scan(&assignmentID); err != nil {
    t.Fatalf("create V120 teacher assignment: %v", err)
  }
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_version_weekdays
      (school_id,academic_year_id,timetable_version_id,iso_weekday,day_state,timing_set_id)
    VALUES($1,$2,$3,1,'working',$4)`,
    fixture.schoolID, yearID, versionA, timingA); err != nil {
    t.Fatalf("configure V120 Monday timing set: %v", err)
  }
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_entries
      (school_id,academic_year_id,timetable_version_id,section_id,subject_id,
       teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
    VALUES($1,$2,$3,$4,$5,$6,$7,$8,1,$9,$9)`,
    fixture.schoolID, yearID, versionA, sectionID, subjectID,
    teacherID, assignmentID, summerP1, fixture.adminPrincipalID); err != nil {
    t.Fatalf("create V120 versioned timetable entry: %v", err)
  }

  // A period cannot be moved to another timing set after a versioned entry
  // references it, even if its new period number/time would otherwise fit.
  _, err = fixture.pool.Exec(ctx, `
    UPDATE public.timetable_periods
       SET timing_set_id=$1, period_number=2, starts_at=TIME '10:30', ends_at=TIME '11:10'
     WHERE id=$2`, timingB, summerP1)
  requirePostgresSQLState(t, err, "23514")

  // Moving an unreferenced period into an overlapping timing set is also
  // rejected by the period overlap predicate.
  _, err = fixture.pool.Exec(ctx, `
    UPDATE public.timetable_periods SET timing_set_id=$1 WHERE id=$2`,
    timingA, winterP1)
  requirePostgresSQLState(t, err, "23514")

  // Legacy rows with NULL timing_set_id still form one AY-wide catalogue.
  if _, err := fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,1,'Legacy P1',TIME '12:00',TIME '12:40')`,
    fixture.schoolID, yearID); err != nil {
    t.Fatalf("create legacy P1: %v", err)
  }
  _, err = fixture.pool.Exec(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,2,'Overlapping legacy P2',TIME '12:30',TIME '13:10')`,
    fixture.schoolID, yearID)
  requirePostgresSQLState(t, err, "23514")

  // Repository reordering swaps only adjacent periods within the selected
  // draft timing set, preserves linked entry identity, and rejects boundaries
  // and period IDs owned by another timing set.
  repo := NewAcademicRepository(fixture.pool)
  reordered, err := repo.ReorderTimetableTimingSetPeriod(
    ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, summerP1, "down",
  )
  if err != nil { t.Fatalf("move Summer P1 down: %v", err) }
  numbers := make(map[int64]int, len(reordered))
  for _, period := range reordered { numbers[period.ID] = period.PeriodNumber }
  if numbers[summerP1] != 2 || numbers[summerP2] != 1 {
    t.Fatalf("adjacent swap did not reorder only the selected timing set: P1=%d P2=%d", numbers[summerP1], numbers[summerP2])
  }
  if _, err := repo.ReorderTimetableTimingSetPeriod(
    ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, summerP1, "down",
  ); err != ErrTimetablePeriodBoundary {
    t.Fatalf("moving last period down should hit boundary, got %v", err)
  }
  restored, err := repo.ReorderTimetableTimingSetPeriod(
    ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, summerP1, "up",
  )
  if err != nil { t.Fatalf("restore Summer P1 order: %v", err) }
  numbers = make(map[int64]int, len(restored))
  for _, period := range restored { numbers[period.ID] = period.PeriodNumber }
  if numbers[summerP1] != 1 || numbers[summerP2] != 2 {
    t.Fatalf("reverse adjacent swap did not restore original order: P1=%d P2=%d", numbers[summerP1], numbers[summerP2])
  }
  if _, err := repo.ReorderTimetableTimingSetPeriod(
    ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, winterP1, "up",
  ); err != ErrTimetableNotFound {
    t.Fatalf("period from another timing set should not be reorderable: %v", err)
  }

  // A period referenced by any timetable allocation cannot be removed.
  if err := repo.DeleteTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, summerP1); err != ErrTimetablePeriodInUse {
    t.Fatalf("delete allocated period = %v, want ErrTimetablePeriodInUse", err)
  }

  // An unused period in a draft version can be removed.
  var unusedPeriodID int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods
      (school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,3,'Unused Summer P3',TIME '10:20',TIME '10:40')
    RETURNING id`, fixture.schoolID, yearID, timingA).Scan(&unusedPeriodID); err != nil {
    t.Fatalf("create unused draft period: %v", err)
  }
  if err := repo.DeleteTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, versionA, timingA, unusedPeriodID); err != nil {
    t.Fatalf("delete unused draft period: %v", err)
  }
  var remains bool
  if err := fixture.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.timetable_periods WHERE id=$1)`, unusedPeriodID).Scan(&remains); err != nil || remains {
    t.Fatalf("deleted draft period still exists=%v err=%v", remains, err)
  }

  // A period attached to a published version is never removable.
  var publishedVersionID, publishedTimingSetID, publishedPeriodID int64
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_versions
      (school_id,academic_year_id,scope_type,day_scope_type,weekday_mask,name,revision_number,status)
    VALUES($1,$2,'school_default','all_week',127,'V120 Published',3,'published')
    RETURNING id`, fixture.schoolID, yearID).Scan(&publishedVersionID); err != nil {
    t.Fatalf("create published version fixture: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_timing_sets(school_id,academic_year_id,timetable_version_id,name,sort_order)
    VALUES($1,$2,$3,'Published timing',1) RETURNING id`,
    fixture.schoolID, yearID, publishedVersionID).Scan(&publishedTimingSetID); err != nil {
    t.Fatalf("create published timing set fixture: %v", err)
  }
  if err := fixture.pool.QueryRow(ctx, `
    INSERT INTO public.timetable_periods(school_id,academic_year_id,timing_set_id,period_number,name,starts_at,ends_at)
    VALUES($1,$2,$3,1,'Published P1',TIME '14:00',TIME '14:40') RETURNING id`,
    fixture.schoolID, yearID, publishedTimingSetID).Scan(&publishedPeriodID); err != nil {
    t.Fatalf("create published period fixture: %v", err)
  }
  if err := repo.DeleteTimetableTimingSetPeriod(ctx, fixture.adminPrincipalID, fixture.schoolID, yearID, publishedVersionID, publishedTimingSetID, publishedPeriodID); err != ErrTimetableNotFound {
    t.Fatalf("delete published period = %v, want ErrTimetableNotFound", err)
  }
  if err := fixture.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM public.timetable_periods WHERE id=$1)`, publishedPeriodID).Scan(&remains); err != nil || !remains {
    t.Fatalf("published period was changed: remains=%v err=%v", remains, err)
  }
}
