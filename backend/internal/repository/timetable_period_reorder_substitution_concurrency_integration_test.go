package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// TestTimetablePeriodReorderSerializesBehindSubstitutionCreationPostgresIntegration
// forces substitution creation to own the timetable entry first while it waits
// on the real V60 slot key. A period reorder must wait for that entry, then
// observe the committed active substitution and reject the edit.
func TestTimetablePeriodReorderSerializesBehindSubstitutionCreationPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorID, &schoolID); err != nil {
		t.Fatalf("load integration actor: %v", err)
	}
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, pool, schoolID)
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	var adminRoleID, teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&adminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load Teacher role: %v", err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorID, adminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilMonday := (int(time.Monday)-int(schoolToday.Weekday())+7)%7
	if daysUntilMonday == 0 { daysUntilMonday = 7 }
	coverDate := schoolToday.AddDate(0, 0, daysUntilMonday+14).Format("2006-01-02")
	weekday := int(time.Monday)

	var yearID, classID, sectionID, subjectID, periodID, neighbourPeriodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Period Reorder Substitution Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, "Period Reorder Race "+suffix).Scan(&classID); err != nil { t.Fatalf("create class: %v", err) }
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil { t.Fatalf("create section: %v", err) }
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,
		schoolID, "Period Reorder Race "+suffix).Scan(&subjectID); err != nil { t.Fatalf("create subject: %v", err) }
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Period Reorder Race',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil { t.Fatalf("create period: %v", err) }
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,2,'Period Reorder Neighbour',TIME '09:45',TIME '10:25') RETURNING id`,
		schoolID, yearID).Scan(&neighbourPeriodID); err != nil { t.Fatalf("create neighbour period: %v", err) }

	createTeacher := func(label string) int64 {
		t.Helper()
		var id int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "per-"+label+"-"+suffix).Scan(&id); err != nil { t.Fatalf("create %s account: %v", label, err) }
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,
			designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			id, schoolID, "PER-"+label+"-"+suffix, "Period Race "+label); err != nil { t.Fatalf("create %s profile: %v", label, err) }
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, id, teacherRoleID, actorID); err != nil { t.Fatalf("grant %s Teacher role: %v", label, err) }
		return id
	}
	originalID := createTeacher("original")
	substituteID := createTeacher("substitute")
	var originalAssignmentID, substituteAssignmentID int64
	for _, item := range []struct{ teacherID int64; target *int64 }{{originalID,&originalAssignmentID},{substituteID,&substituteAssignmentID}} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			schoolID, yearID, sectionID, subjectID, item.teacherID, actorID).Scan(item.target); err != nil {
			t.Fatalf("create assignment for teacher %d: %v", item.teacherID, err)
		}
	}
	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,
		 period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalID, originalAssignmentID, periodID, weekday, actorID).Scan(&entryID); err != nil {
		t.Fatalf("create recurring timetable entry: %v", err)
	}

	lockText := fmt.Sprintf("%d:%d:%d:%d", schoolID, substituteID, weekday, periodID)
	var lockKey int64
	if err := pool.QueryRow(ctx, `SELECT hashtextextended($1,0)`, lockText).Scan(&lockKey); err != nil { t.Fatalf("compute substitution slot key: %v", err) }
	barrierConn, err := pool.Acquire(ctx)
	if err != nil { t.Fatalf("acquire slot barrier: %v", err) }
	defer barrierConn.Release()
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil { t.Fatalf("hold slot key: %v", err) }
	barrierHeld := true
	defer func(){ if barrierHeld { _,_ = barrierConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey) } }()

	substitutionResults := make(chan error, 1)
	go func(){
		_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(ctx, actorID, schoolID,
			entryID, originalID, substituteID, coverDate, nil, "Race with period reorder")
		substitutionResults <- createErr
	}()
	deadline := time.Now().Add(10*time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks WHERE locktype='advisory'
			AND NOT granted AND objsubid=1
			AND classid=(($1::bigint >> 32) & 4294967295)::oid
			AND objid=($1::bigint & 4294967295)::oid`, lockKey).Scan(&waiting); err != nil { t.Fatalf("inspect substitution slot waiter: %v", err) }
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("substitution did not reach held slot key; waiters=%d", waiting) }
		time.Sleep(10*time.Millisecond)
	}

	periodResults := make(chan error,1)
	go func(){
		_, saveErr := NewAcademicRepository(pool).ReorderTimetablePeriod(ctx, actorID, schoolID, yearID, periodID, "down")
		periodResults <- saveErr
	}()
	deadline = time.Now().Add(10*time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%SELECT id FROM timetable_entries%'`).Scan(&waiting); err != nil { t.Fatalf("inspect period-edit entry waiter: %v", err) }
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("period reorder did not wait behind substitution's entry lock; waiters=%d", waiting) }
		time.Sleep(10*time.Millisecond)
	}
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil { t.Fatalf("release substitution slot key: %v", err) }
	barrierHeld = false

	select {
	case got := <-substitutionResults:
		if got != nil { t.Fatalf("substitution failed unexpectedly: %v", got) }
	case <-ctx.Done(): t.Fatalf("substitution did not finish: %v", ctx.Err())
	}
	select {
	case got := <-periodResults:
		if !errors.Is(got, ErrTimetableSubstitutionConflict) { t.Fatalf("period reorder error=%v; want ErrTimetableSubstitutionConflict", got) }
	case <-ctx.Done(): t.Fatalf("period reorder did not finish after substitution commit: %v", ctx.Err())
	}

	var periodNumber, neighbourNumber int
	if err := pool.QueryRow(ctx, `SELECT period_number FROM timetable_periods WHERE id=$1 AND school_id=$2 AND academic_year_id=$3`,
		periodID, schoolID, yearID).Scan(&periodNumber); err != nil { t.Fatalf("read target period after race: %v", err) }
	if err := pool.QueryRow(ctx, `SELECT period_number FROM timetable_periods WHERE id=$1 AND school_id=$2 AND academic_year_id=$3`,
		neighbourPeriodID, schoolID, yearID).Scan(&neighbourNumber); err != nil { t.Fatalf("read neighbour period after race: %v", err) }
	if periodNumber != 1 || neighbourNumber != 2 { t.Fatalf("period reorder partially applied: target=%d neighbour=%d; want 1 and 2", periodNumber, neighbourNumber) }
	var reorderAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE school_id=$1 AND action='school.timetable.period.reordered' AND resource_id=$2`,
		schoolID, fmt.Sprint(periodID)).Scan(&reorderAudits); err != nil { t.Fatalf("read reorder audit: %v", err) }
	if reorderAudits != 0 { t.Fatalf("period reorder audit count=%d; want 0 after rejected reorder", reorderAudits) }
	var activeCovers int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date AND status='active'
		  AND substitute_teacher_principal_id=$4`, schoolID, entryID, coverDate, substituteID).Scan(&activeCovers); err != nil {
		t.Fatalf("verify active substitution: %v", err)
	}
	if activeCovers != 1 { t.Fatalf("active substitution count=%d; want 1", activeCovers) }
}
