package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

// TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration
// pauses assignment-end inside the timetable UPDATE trigger after it has locked
// both the assignment and linked entry. Substitution creation then reaches V61
// and waits on that same entry row. Releasing the trigger's real slot lock must
// let assignment-end commit first; the waiting substitution must revalidate the
// now-reassigned entry and fail without leaving partial history.
func TestTeacherAssignmentEndAndSubstitutionCreationSerializeOnLinkedEntryPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).
		Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to integration actor: %v", err)
	}
	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilMonday := (int(time.Monday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilMonday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Assignment Substitution Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Assignment Substitution Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Assignment Substitution Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Assignment Race Period',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "asr-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, code+"-"+suffix, "Assignment Race "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	originalTeacherID := createTeacher("original", "ASR-ORIG")
	replacementTeacherID := createTeacher("replacement", "ASR-REPL")
	substituteTeacherID := createTeacher("substitute", "ASR-SUB")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{originalTeacherID, replacementTeacherID, substituteTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var endingAssignmentID, replacementAssignmentID, substituteAssignmentID int64
	for _, item := range []struct {
		teacherID int64
		target *int64
	}{
		{originalTeacherID, &endingAssignmentID},
		{replacementTeacherID, &replacementAssignmentID},
		{substituteTeacherID, &substituteAssignmentID},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			schoolID, yearID, sectionID, subjectID, item.teacherID, actorPrincipalID).Scan(item.target); err != nil {
			t.Fatalf("create teacher-subject assignment for %d: %v", item.teacherID, err)
		}
	}

	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID,
		endingAssignmentID, periodID, actorPrincipalID).Scan(&entryID); err != nil {
		t.Fatalf("create recurring timetable entry: %v", err)
	}

	// The recurring-entry UPDATE trigger takes this exact teacher/day/period
	// advisory key after assignment-end has locked the assignment and entry.
	lockText := fmt.Sprintf("%d:%d:1:%d", schoolID, replacementTeacherID, periodID)
	var lockKey int64
	if err := pool.QueryRow(ctx, `SELECT hashtextextended($1,0)`, lockText).Scan(&lockKey); err != nil {
		t.Fatalf("compute replacement teacher slot lock: %v", err)
	}
	barrierConn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire slot-lock barrier connection: %v", err)
	}
	defer barrierConn.Release()
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil {
		t.Fatalf("hold replacement teacher slot lock: %v", err)
	}
	barrierHeld := true
	defer func() {
		if barrierHeld {
			_, _ = barrierConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		}
	}()

	type endOutcome struct {
		result *EndTeacherSubjectAssignmentResult
		err error
	}
	endResults := make(chan endOutcome, 1)
	go func() {
		result, endErr := NewAcademicRepository(pool).EndTeacherSubjectAssignmentWithResolutions(
			ctx, actorPrincipalID, schoolID, endingAssignmentID, now,
			[]TeacherAssignmentTimetableResolution{{
				TimetableEntryID: entryID,
				ReplacementAssignmentID: &replacementAssignmentID,
			}},
		)
		endResults <- endOutcome{result: result, err: endErr}
	}()

	// Observe the actual UPDATE-trigger advisory wait. This proves the
	// assignment-end transaction already owns the assignment and entry locks.
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks
			WHERE locktype='advisory' AND NOT granted AND objsubid=1
			AND classid=(($1::bigint >> 32) & 4294967295)::oid
			AND objid=($1::bigint & 4294967295)::oid`, lockKey).Scan(&waiting); err != nil {
			t.Fatalf("inspect assignment-end slot-lock waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("assignment-end did not reach the replacement slot trigger lock; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	substitutionResults := make(chan error, 1)
	go func() {
		_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
			ctx, actorPrincipalID, schoolID, entryID, originalTeacherID,
			substituteTeacherID, coverDate, nil, "Race with teacher assignment end",
		)
		substitutionResults <- createErr
	}()

	// The V61 INSERT trigger must now be waiting for the entry row already
	// locked by assignment-end. Release only after observing that real wait.
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%INSERT INTO staff_substitutions%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect substitution entry-lock waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("substitution creation did not wait behind assignment-end; waiting inserts=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil {
		t.Fatalf("release replacement teacher slot lock: %v", err)
	}
	barrierHeld = false

	select {
	case got := <-endResults:
		if got.err != nil {
			t.Fatalf("assignment-end failed unexpectedly: %v", got.err)
		}
		if got.result == nil || got.result.ReplacedEntries != 1 || got.result.RemovedEntries != 0 {
			t.Fatalf("assignment-end result=%+v; want one replacement and no removals", got.result)
		}
	case <-ctx.Done():
		t.Fatalf("assignment-end did not finish after slot lock release: %v", ctx.Err())
	}
	select {
	case got := <-substitutionResults:
		if got == nil {
			t.Fatal("substitution unexpectedly succeeded after the entry was reassigned")
		}
	case <-ctx.Done():
		t.Fatalf("substitution did not finish after assignment-end committed: %v", ctx.Err())
	}

	var actualTeacherID, actualAssignmentID int64
	if err := pool.QueryRow(ctx, `SELECT teacher_principal_id,teacher_subject_assignment_id
		FROM timetable_entries WHERE id=$1 AND school_id=$2`, entryID, schoolID).
		Scan(&actualTeacherID, &actualAssignmentID); err != nil {
		t.Fatalf("read final timetable entry: %v", err)
	}
	if actualTeacherID != replacementTeacherID || actualAssignmentID != replacementAssignmentID {
		t.Fatalf("entry final teacher/assignment=(%d,%d), want (%d,%d)",
			actualTeacherID, actualAssignmentID, replacementTeacherID, replacementAssignmentID)
	}
	var substitutionCount, assignmentEndAudits, entryReplacementAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2`, schoolID, entryID).Scan(&substitutionCount); err != nil {
		t.Fatalf("verify no partial substitution history: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='teacher_subject_assignment'
		  AND resource_id=$2 AND action='school.teacher_subject_assignment.ended'`,
		schoolID, fmt.Sprint(endingAssignmentID)).Scan(&assignmentEndAudits); err != nil {
		t.Fatalf("verify assignment-end audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='timetable_entry'
		  AND resource_id=$2 AND action='school.timetable.entry.reassigned_for_assignment_end'`,
		schoolID, fmt.Sprint(entryID)).Scan(&entryReplacementAudits); err != nil {
		t.Fatalf("verify timetable replacement audit: %v", err)
	}
	if substitutionCount != 0 || assignmentEndAudits != 1 || entryReplacementAudits != 1 {
		t.Fatalf("final persisted state substitutions=%d assignment-end audits=%d entry replacement audits=%d; want 0,1,1",
			substitutionCount, assignmentEndAudits, entryReplacementAudits)
	}
}


// TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration
// forces a future substitution to acquire the ending teacher's assignment first.
// Assignment-end must then reject the end rather than orphaning that active cover.
func TestTeacherAssignmentEndRejectsFutureSubstitutionOnEndingTeacherPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilWednesday := (int(time.Wednesday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilWednesday == 0 {
		daysUntilWednesday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilWednesday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status) VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`, schoolID, "Assignment Replacement Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at) VALUES($1,$2,1,'Assignment Replacement Race Period',TIME '09:00',TIME '09:40') RETURNING id`, schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`, schoolID, "asb-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`, principalID, schoolID, code+"-"+suffix, "Assignment Replacement "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	endingTeacherID := createTeacher("ending", "ASB-END")
	replacementTeacherID := createTeacher("replacement", "ASB-REPL")
	originalTeacherID := createTeacher("cover", "ASB-ORIG")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{endingTeacherID, replacementTeacherID, originalTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var endingAssignmentID, replacementAssignmentID, originalAssignmentID int64
	for _, item := range []struct { teacherID int64; target *int64 }{
		{endingTeacherID, &endingAssignmentID},
		{replacementTeacherID, &replacementAssignmentID},
		{originalTeacherID, &originalAssignmentID},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, schoolID, yearID, sectionID, subjectID, item.teacherID, actorPrincipalID).Scan(item.target); err != nil {
			t.Fatalf("create teacher-subject assignment for %d: %v", item.teacherID, err)
		}
	}

	entryIDs := make([]int64, 0, 2)
	for _, day := range []int{1, 2} {
		var entryID int64
		if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`, schoolID, yearID, sectionID, subjectID, endingTeacherID, endingAssignmentID, periodID, day, actorPrincipalID).Scan(&entryID); err != nil {
			t.Fatalf("create linked timetable entry for weekday %d: %v", day, err)
		}
		entryIDs = append(entryIDs, entryID)
	}
	var substitutionEntryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,3,$8,$8) RETURNING id`, schoolID, yearID, sectionID, subjectID, originalTeacherID, originalAssignmentID, periodID, actorPrincipalID).Scan(&substitutionEntryID); err != nil {
		t.Fatalf("create independent substitution entry: %v", err)
	}

	// Hold the ending teacher's assignment row. Queue substitution first so
	// it owns the independent entry and waits on the matching assignment.
	barrierConn, err := pool.Acquire(ctx)
	if err != nil { t.Fatalf("acquire ending-assignment barrier: %v", err) }
	defer barrierConn.Release()
	barrierTx, err := barrierConn.Begin(ctx)
	if err != nil { t.Fatalf("begin ending-assignment barrier: %v", err) }
	defer func() { _ = barrierTx.Rollback(context.Background()) }()
	var lockedAssignmentID int64
	if err := barrierTx.QueryRow(ctx, `SELECT id FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 FOR UPDATE`, endingAssignmentID, schoolID).Scan(&lockedAssignmentID); err != nil {
		t.Fatalf("hold ending assignment row: %v", err)
	}
	substitutionResults := make(chan *StaffSubstitution, 1)
	substitutionErrors := make(chan error, 1)
	go func() {
		result, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
			ctx, actorPrincipalID, schoolID, substitutionEntryID, originalTeacherID,
			endingTeacherID, coverDate, nil, "Race with assignment end",
		)
		substitutionResults <- result
		substitutionErrors <- createErr
	}()
	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%INSERT INTO staff_substitutions%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect substitution assignment-row waiter: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("substitution did not queue on ending assignment row; waiters=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	// Assignment-end queues behind substitution on the same assignment row.
	type endOutcome struct { result *EndTeacherSubjectAssignmentResult; err error }
	endResults := make(chan endOutcome, 1)
	go func() {
		result, endErr := NewAcademicRepository(pool).EndTeacherSubjectAssignmentWithResolutions(
			ctx, actorPrincipalID, schoolID, endingAssignmentID, now,
			[]TeacherAssignmentTimetableResolution{
				{TimetableEntryID: entryIDs[0], ReplacementAssignmentID: &replacementAssignmentID},
				{TimetableEntryID: entryIDs[1], ReplacementAssignmentID: &replacementAssignmentID},
			},
		)
		endResults <- endOutcome{result: result, err: endErr}
	}()
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock'
			AND query ILIKE '%SELECT academic_year_id,section_id,subject_id,teacher_principal_id%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect assignment-end waiter: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("assignment-end did not queue behind substitution; waiters=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	if err := barrierTx.Commit(ctx); err != nil { t.Fatalf("release ending assignment row: %v", err) }
	var substitution *StaffSubstitution
	select {
	case substitution = <-substitutionResults:
		if err := <-substitutionErrors; err != nil { t.Fatalf("substitution failed before assignment-end: %v", err) }
		if substitution == nil || substitution.Status != "active" {
			t.Fatalf("substitution result=%+v; want active future cover", substitution)
		}
	case <-ctx.Done(): t.Fatalf("substitution did not finish after assignment barrier release: %v", ctx.Err())
	}
	select {
	case got := <-endResults:
		if got.err == nil { t.Fatalf("assignment-end unexpectedly succeeded despite future active substitution: result=%+v", got.result) }
		if got.result != nil { t.Fatalf("failed assignment-end returned result=%+v", got.result) }
	case <-ctx.Done(): t.Fatalf("assignment-end did not finish after substitution committed: %v", ctx.Err())
	}

	var linkedEntriesUnchanged int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries
		WHERE school_id=$1 AND id=ANY($2::bigint[])
		  AND teacher_principal_id=$3 AND teacher_subject_assignment_id=$4`,
		schoolID, entryIDs, endingTeacherID, endingAssignmentID).Scan(&linkedEntriesUnchanged); err != nil {
		t.Fatalf("verify linked entries rolled back unchanged: %v", err)
	}
	if linkedEntriesUnchanged != 2 { t.Fatalf("linked entries unchanged=%d; want 2", linkedEntriesUnchanged) }

	var assignmentStillOpen int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 AND effective_to IS NULL AND revoked_at IS NULL`,
		endingAssignmentID, schoolID).Scan(&assignmentStillOpen); err != nil {
		t.Fatalf("verify ending assignment remains effective: %v", err)
	}
	var substitutionRows, substitutionAudits, assignmentAudits, entryAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND id=$2 AND timetable_entry_id=$3
		  AND status='active' AND substitute_teacher_principal_id=$4`,
		schoolID, substitution.ID, substitutionEntryID, endingTeacherID).Scan(&substitutionRows); err != nil {
		t.Fatalf("verify active future substitution: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution'
		  AND resource_id=$2 AND action='staff.substitution.assigned'`,
		schoolID, fmt.Sprint(substitution.ID)).Scan(&substitutionAudits); err != nil {
		t.Fatalf("verify substitution audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='teacher_subject_assignment'
		  AND resource_id=$2 AND action='school.teacher_subject_assignment.ended'`,
		schoolID, fmt.Sprint(endingAssignmentID)).Scan(&assignmentAudits); err != nil {
		t.Fatalf("verify no assignment-end audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='timetable_entry'
		  AND resource_id=ANY($2::text[])
		  AND action='school.timetable.entry.reassigned_for_assignment_end'`,
		schoolID, []string{fmt.Sprint(entryIDs[0]), fmt.Sprint(entryIDs[1])}).Scan(&entryAudits); err != nil {
		t.Fatalf("verify no timetable replacement audits: %v", err)
	}
	if assignmentStillOpen != 1 || substitutionRows != 1 || substitutionAudits != 1 ||
		assignmentAudits != 0 || entryAudits != 0 {
		t.Fatalf("persisted state open assignment=%d substitutions=%d substitution audits=%d assignment audits=%d entry audits=%d; want 1,1,1,0,0",
			assignmentStillOpen, substitutionRows, substitutionAudits, assignmentAudits, entryAudits)
	}
}


func TestTeacherAssignmentEndFirstRejectsQueuedSubstitutionPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	effectiveTo, parseErr := time.Parse("2006-01-02", schoolTodayDate)
	if parseErr != nil { t.Fatalf("parse school-local effective-to date: %v", parseErr) }
	daysUntilWednesday := (int(time.Wednesday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilWednesday == 0 {
		daysUntilWednesday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilWednesday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status) VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`, schoolID, "Assignment Replacement Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at) VALUES($1,$2,1,'Assignment Replacement Race Period',TIME '09:00',TIME '09:40') RETURNING id`, schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`, schoolID, "asb-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`, principalID, schoolID, code+"-"+suffix, "Assignment Replacement "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	endingTeacherID := createTeacher("ending", "ASB-END")
	replacementTeacherID := createTeacher("replacement", "ASB-REPL")
	originalTeacherID := createTeacher("cover", "ASB-ORIG")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{endingTeacherID, replacementTeacherID, originalTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var endingAssignmentID, replacementAssignmentID, originalAssignmentID int64
	for _, item := range []struct { teacherID int64; target *int64 }{
		{endingTeacherID, &endingAssignmentID},
		{replacementTeacherID, &replacementAssignmentID},
		{originalTeacherID, &originalAssignmentID},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, schoolID, yearID, sectionID, subjectID, item.teacherID, actorPrincipalID).Scan(item.target); err != nil {
			t.Fatalf("create teacher-subject assignment for %d: %v", item.teacherID, err)
		}
	}

	entryIDs := make([]int64, 0, 2)
	for _, day := range []int{1, 2} {
		var entryID int64
		if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`, schoolID, yearID, sectionID, subjectID, endingTeacherID, endingAssignmentID, periodID, day, actorPrincipalID).Scan(&entryID); err != nil {
			t.Fatalf("create linked timetable entry for weekday %d: %v", day, err)
		}
		entryIDs = append(entryIDs, entryID)
	}
	var substitutionEntryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,3,$8,$8) RETURNING id`, schoolID, yearID, sectionID, subjectID, originalTeacherID, originalAssignmentID, periodID, actorPrincipalID).Scan(&substitutionEntryID); err != nil {
		t.Fatalf("create independent substitution entry: %v", err)
	}

	// Hold the first linked timetable entry. Assignment-end must acquire the
	// assignment row first, then queue on this entry. A substitution for the
	// independent cover entry will own that entry and queue on the assignment.
	barrierConn, err := pool.Acquire(ctx)
	if err != nil { t.Fatalf("acquire linked-entry barrier: %v", err) }
	defer barrierConn.Release()
	barrierTx, err := barrierConn.Begin(ctx)
	if err != nil { t.Fatalf("begin linked-entry barrier: %v", err) }
	defer func() { _ = barrierTx.Rollback(context.Background()) }()
	var lockedEntryID int64
	if err := barrierTx.QueryRow(ctx, `SELECT id FROM timetable_entries
		WHERE id=$1 AND school_id=$2 FOR UPDATE`, entryIDs[0], schoolID).Scan(&lockedEntryID); err != nil {
		t.Fatalf("hold first linked timetable entry: %v", err)
	}

	type endOutcome struct { result *EndTeacherSubjectAssignmentResult; err error }
	endResults := make(chan endOutcome, 1)
	go func() {
		result, endErr := NewAcademicRepository(pool).EndTeacherSubjectAssignmentWithResolutions(
			ctx, actorPrincipalID, schoolID, endingAssignmentID, effectiveTo,
			[]TeacherAssignmentTimetableResolution{
				{TimetableEntryID: entryIDs[0], ReplacementAssignmentID: &replacementAssignmentID},
				{TimetableEntryID: entryIDs[1], ReplacementAssignmentID: &replacementAssignmentID},
			},
		)
		endResults <- endOutcome{result: result, err: endErr}
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock'
			  AND query ILIKE '%SELECT id FROM timetable_entries%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect assignment-end linked-entry waiter: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("assignment-end did not lock the assignment and queue on linked entry; waiters=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	// The substitution owns a different recurring entry and then waits for the
	// same substitute assignment row already held by assignment-end. There is
	// no row-lock cycle: assignment-end does not need this independent entry.
	substitutionResults := make(chan *StaffSubstitution, 1)
	substitutionErrors := make(chan error, 1)
	go func() {
		result, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
			ctx, actorPrincipalID, schoolID, substitutionEntryID, originalTeacherID,
			endingTeacherID, coverDate, nil, "Queued behind assignment end",
		)
		substitutionResults <- result
		substitutionErrors <- createErr
	}()
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock'
			  AND query ILIKE '%INSERT INTO staff_substitutions%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect queued substitution: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("substitution did not queue on the ending assignment; waiters=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	if err := barrierTx.Commit(ctx); err != nil { t.Fatalf("release linked-entry barrier: %v", err) }
	select {
	case got := <-endResults:
		if got.err != nil { t.Fatalf("assignment-end failed unexpectedly: %v", got.err) }
		if got.result == nil || got.result.ReplacedEntries != 2 || got.result.RemovedEntries != 0 {
			t.Fatalf("assignment-end result=%+v; want two replacements and no removals", got.result)
		}
	case <-ctx.Done():
		t.Fatalf("assignment-end did not finish after linked-entry release: %v", ctx.Err())
	}

	select {
	case got := <-substitutionResults:
		if got != nil { t.Fatalf("substitution unexpectedly succeeded after its assignment ended: %+v", got) }
	case <-ctx.Done():
		t.Fatalf("queued substitution did not finish after assignment-end commit: %v", ctx.Err())
	}
	if gotErr := <-substitutionErrors; !errors.Is(gotErr, ErrInvalidStaffSubstitution) {
		t.Fatalf("queued substitution error=%v; want ErrInvalidStaffSubstitution from V114 post-lock eligibility recheck", gotErr)
	}

	var linkedEntriesReplaced int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries
		WHERE school_id=$1 AND id=ANY($2::bigint[])
		  AND teacher_principal_id=$3 AND teacher_subject_assignment_id=$4`,
		schoolID, entryIDs, replacementTeacherID, replacementAssignmentID).Scan(&linkedEntriesReplaced); err != nil {
		t.Fatalf("verify linked timetable entries were replaced: %v", err)
	}
	if linkedEntriesReplaced != 2 { t.Fatalf("linked entries replaced=%d; want 2", linkedEntriesReplaced) }

	var assignmentEnded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 AND effective_to=$3::date AND revoked_at IS NULL`,
		endingAssignmentID, schoolID, schoolTodayDate).Scan(&assignmentEnded); err != nil {
		t.Fatalf("verify ending assignment effective date: %v", err)
	}
	var substitutionRows, substitutionAudits, assignmentAudits, entryAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2`, schoolID, substitutionEntryID).Scan(&substitutionRows); err != nil {
		t.Fatalf("verify no partial substitution history: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='staff_substitution'
		  AND action='staff.substitution.assigned'
		  AND metadata->>'timetable_entry_id'=$2::text`, schoolID, fmt.Sprint(substitutionEntryID)).Scan(&substitutionAudits); err != nil {
		t.Fatalf("verify no substitution audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='teacher_subject_assignment'
		  AND resource_id=$2 AND action='school.teacher_subject_assignment.ended'`,
		schoolID, fmt.Sprint(endingAssignmentID)).Scan(&assignmentAudits); err != nil {
		t.Fatalf("verify assignment-end audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND resource_type='timetable_entry'
		  AND resource_id=ANY($2::text[])
		  AND action='school.timetable.entry.reassigned_for_assignment_end'`,
		schoolID, []string{fmt.Sprint(entryIDs[0]), fmt.Sprint(entryIDs[1])}).Scan(&entryAudits); err != nil {
		t.Fatalf("verify timetable replacement audits: %v", err)
	}
	if substitutionRows != 0 || substitutionAudits != 0 || assignmentAudits != 1 || entryAudits != 2 {
		t.Fatalf("persisted state substitutions=%d substitution audits=%d assignment audits=%d entry audits=%d; want 0,0,1,2",
			substitutionRows, substitutionAudits, assignmentAudits, entryAudits)
	}

}

// TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration
// queues assignment-end ahead of substitution on the same replacement-assignment
// row. The substitution owns a different entry and slot, so both operations must
// complete in lock-queue order with consistent timetable, coverage and audit state.
func TestTeacherAssignmentReplacementSerializesWithSubstitutionEligibilityPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilWednesday := (int(time.Wednesday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilWednesday == 0 {
		daysUntilWednesday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilWednesday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status) VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`, schoolID, "Assignment Replacement Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`, schoolID, "Assignment Replacement Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at) VALUES($1,$2,1,'Assignment Replacement Race Period',TIME '09:00',TIME '09:40') RETURNING id`, schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`, schoolID, "asb-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type) VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`, principalID, schoolID, code+"-"+suffix, "Assignment Replacement "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	endingTeacherID := createTeacher("ending", "ASB-END")
	replacementTeacherID := createTeacher("replacement", "ASB-REPL")
	originalTeacherID := createTeacher("cover", "ASB-ORIG")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{endingTeacherID, replacementTeacherID, originalTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var endingAssignmentID, replacementAssignmentID, originalAssignmentID int64
	for _, item := range []struct { teacherID int64; target *int64 }{
		{endingTeacherID, &endingAssignmentID},
		{replacementTeacherID, &replacementAssignmentID},
		{originalTeacherID, &originalAssignmentID},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id) VALUES($1,$2,$3,$4,$5,$6) RETURNING id`, schoolID, yearID, sectionID, subjectID, item.teacherID, actorPrincipalID).Scan(item.target); err != nil {
			t.Fatalf("create teacher-subject assignment for %d: %v", item.teacherID, err)
		}
	}

	entryIDs := make([]int64, 0, 2)
	for _, day := range []int{1, 2} {
		var entryID int64
		if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`, schoolID, yearID, sectionID, subjectID, endingTeacherID, endingAssignmentID, periodID, day, actorPrincipalID).Scan(&entryID); err != nil {
			t.Fatalf("create linked timetable entry for weekday %d: %v", day, err)
		}
		entryIDs = append(entryIDs, entryID)
	}
	var substitutionEntryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,3,$8,$8) RETURNING id`, schoolID, yearID, sectionID, subjectID, originalTeacherID, originalAssignmentID, periodID, actorPrincipalID).Scan(&substitutionEntryID); err != nil {
		t.Fatalf("create independent substitution entry: %v", err)
	}

	// Hold the replacement assignment row, then queue assignment-end first.
	barrierConn, err := pool.Acquire(ctx)
	if err != nil { t.Fatalf("acquire replacement-assignment barrier: %v", err) }
	defer barrierConn.Release()
	barrierTx, err := barrierConn.Begin(ctx)
	if err != nil { t.Fatalf("begin replacement-assignment barrier: %v", err) }
	defer func() { _ = barrierTx.Rollback(context.Background()) }()
	var lockedAssignmentID int64
	if err := barrierTx.QueryRow(ctx, `SELECT id FROM teacher_subject_assignments WHERE id=$1 AND school_id=$2 FOR UPDATE`, replacementAssignmentID, schoolID).Scan(&lockedAssignmentID); err != nil {
		t.Fatalf("hold replacement assignment row: %v", err)
	}

	type endOutcome struct { result *EndTeacherSubjectAssignmentResult; err error }
	endResults := make(chan endOutcome, 1)
	go func() {
		result, endErr := NewAcademicRepository(pool).EndTeacherSubjectAssignmentWithResolutions(ctx, actorPrincipalID, schoolID, endingAssignmentID, now,
			[]TeacherAssignmentTimetableResolution{
				{TimetableEntryID: entryIDs[0], ReplacementAssignmentID: &replacementAssignmentID},
				{TimetableEntryID: entryIDs[1], ReplacementAssignmentID: &replacementAssignmentID},
			})
		endResults <- endOutcome{result: result, err: endErr}
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock' AND query ILIKE '%FROM teacher_subject_assignments a%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect assignment-end replacement-row waiter: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("assignment-end did not queue on replacement assignment row; waiters=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	substitutionResults := make(chan *StaffSubstitution, 1)
	substitutionErrors := make(chan error, 1)
	go func() {
		result, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(ctx, actorPrincipalID, schoolID, substitutionEntryID, originalTeacherID,
			replacementTeacherID, coverDate, nil, "Race with replacement assignment lock")
		substitutionResults <- result
		substitutionErrors <- createErr
	}()
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity WHERE wait_event_type='Lock' AND query ILIKE '%INSERT INTO staff_substitutions%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect substitution replacement-row waiter: %v", err)
		}
		if waiting == 1 { break }
		if time.Now().After(deadline) { t.Fatalf("substitution did not queue behind assignment-end; waiting inserts=%d", waiting) }
		time.Sleep(10 * time.Millisecond)
	}

	if err := barrierTx.Commit(ctx); err != nil { t.Fatalf("release replacement assignment row: %v", err) }
	select {
	case got := <-endResults:
		if got.err != nil { t.Fatalf("assignment-end failed unexpectedly: %v", got.err) }
		if got.result == nil || got.result.ReplacedEntries != 2 || got.result.RemovedEntries != 0 {
			t.Fatalf("assignment-end result=%+v; want two replacements and no removals", got.result)
		}
	case <-ctx.Done(): t.Fatalf("assignment-end did not finish: %v", ctx.Err())
	}
	var substitution *StaffSubstitution
	select {
	case substitution = <-substitutionResults:
		if err := <-substitutionErrors; err != nil { t.Fatalf("substitution failed after assignment-end committed: %v", err) }
		if substitution == nil || substitution.Status != "active" { t.Fatalf("substitution result=%+v; want active coverage", substitution) }
	case <-ctx.Done(): t.Fatalf("substitution did not finish: %v", ctx.Err())
	}

	var replacedCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id=$1 AND id=ANY($2::bigint[]) AND teacher_principal_id=$3 AND teacher_subject_assignment_id=$4`, schoolID, entryIDs, replacementTeacherID, replacementAssignmentID).Scan(&replacedCount); err != nil {
		t.Fatalf("verify linked entries were replaced: %v", err)
	}
	if replacedCount != 2 { t.Fatalf("replacement timetable entries=%d; want 2", replacedCount) }
	var unchangedOriginal int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id=$1 AND id=$2 AND teacher_principal_id=$3 AND teacher_subject_assignment_id=$4`, schoolID, substitutionEntryID, originalTeacherID, originalAssignmentID).Scan(&unchangedOriginal); err != nil {
		t.Fatalf("verify substitution entry remains unchanged: %v", err)
	}
	if unchangedOriginal != 1 { t.Fatalf("independent substitution entry state count=%d; want 1", unchangedOriginal) }

	var substitutionRows, substitutionAudits, assignmentAudits, entryAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND id=$2 AND timetable_entry_id=$3 AND status='active' AND substitute_teacher_principal_id=$4`, schoolID, substitution.ID, substitutionEntryID, replacementTeacherID).Scan(&substitutionRows); err != nil {
		t.Fatalf("verify active substitution row: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution' AND resource_id=$2 AND action='staff.substitution.assigned'`, schoolID, fmt.Sprint(substitution.ID)).Scan(&substitutionAudits); err != nil {
		t.Fatalf("verify substitution audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='teacher_subject_assignment' AND resource_id=$2 AND action='school.teacher_subject_assignment.ended'`, schoolID, fmt.Sprint(endingAssignmentID)).Scan(&assignmentAudits); err != nil {
		t.Fatalf("verify assignment-end audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events WHERE school_id=$1 AND resource_type='timetable_entry' AND resource_id=ANY($2::text[]) AND action='school.timetable.entry.reassigned_for_assignment_end'`, schoolID, []string{fmt.Sprint(entryIDs[0]), fmt.Sprint(entryIDs[1])}).Scan(&entryAudits); err != nil {
		t.Fatalf("verify entry replacement audits: %v", err)
	}
	if substitutionRows != 1 || substitutionAudits != 1 || assignmentAudits != 1 || entryAudits != 2 {
		t.Fatalf("persisted state substitutions=%d substitution audits=%d assignment audits=%d entry audits=%d; want 1,1,1,2", substitutionRows, substitutionAudits, assignmentAudits, entryAudits)
	}
}


// TestSubstitutionCreationSerializesWithTimetableEntryDeletionPostgresIntegration
// forces substitution creation to own the recurring entry before a concurrent
// delete queues on that row. The substitution must commit first; deletion must
// then observe immutable history and fail without removing the entry.
func TestSubstitutionCreationSerializesWithTimetableEntryDeletionPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).
		Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to integration actor: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilMonday := (int(time.Monday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilMonday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Substitution Entry Delete Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Substitution Entry Delete Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Substitution Entry Delete Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Entry Delete Race Period',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "sdr-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, code+"-"+suffix, "Entry Delete Race "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	originalTeacherID := createTeacher("original", "SDR-ORIG")
	substituteTeacherID := createTeacher("substitute", "SDR-SUB")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{originalTeacherID, substituteTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var substituteAssignmentID int64
	if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, substituteTeacherID, actorPrincipalID).Scan(&substituteAssignmentID); err != nil {
		t.Fatalf("create substitute teacher-subject assignment: %v", err)
	}
	var originalAssignmentID int64
	if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID, actorPrincipalID).Scan(&originalAssignmentID); err != nil {
		t.Fatalf("create original teacher-subject assignment: %v", err)
	}
	if substituteAssignmentID <= 0 || originalAssignmentID <= 0 {
		t.Fatalf("teacher assignment IDs must be positive: substitute=%d original=%d", substituteAssignmentID, originalAssignmentID)
	}
	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID,
		originalAssignmentID, periodID, actorPrincipalID).Scan(&entryID); err != nil {
		t.Fatalf("create recurring timetable entry: %v", err)
	}

	// Hold the exact V61 substitute/day/period advisory key. Substitution
	// creation must first lock the recurring entry, then wait on this key.
	lockText := fmt.Sprintf("%d:%d:1:%d", schoolID, substituteTeacherID, periodID)
	var lockKey int64
	if err := pool.QueryRow(ctx, `SELECT hashtextextended($1,0)`, lockText).Scan(&lockKey); err != nil {
		t.Fatalf("compute substitute slot lock: %v", err)
	}
	barrierConn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire slot-lock barrier connection: %v", err)
	}
	defer barrierConn.Release()
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil {
		t.Fatalf("hold substitute slot lock: %v", err)
	}
	barrierHeld := true
	defer func() {
		if barrierHeld {
			_, _ = barrierConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		}
	}()

	substitutionResults := make(chan error, 1)
	go func() {
		_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
			ctx, actorPrincipalID, schoolID, entryID, originalTeacherID,
			substituteTeacherID, coverDate, nil, "Race with timetable entry deletion",
		)
		substitutionResults <- createErr
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks
			WHERE locktype='advisory' AND NOT granted AND objsubid=1
			AND classid=(($1::bigint >> 32) & 4294967295)::oid
			AND objid=($1::bigint & 4294967295)::oid`, lockKey).Scan(&waiting); err != nil {
			t.Fatalf("inspect substitution slot-lock waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("substitution did not reach the held slot lock; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	deleteResults := make(chan error, 1)
	go func() {
		deleteResults <- NewAcademicRepository(pool).DeleteTimetableEntry(ctx, actorPrincipalID, schoolID, yearID, entryID)
	}()

	// The DELETE must queue on the entry row already owned by V61 before the
	// slot barrier is released. This establishes the interleaving, not a sleep.
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%DELETE FROM timetable_entries%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect timetable-entry delete waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timetable-entry delete did not queue behind substitution; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil {
		t.Fatalf("release substitute slot lock: %v", err)
	}
	barrierHeld = false

	select {
	case got := <-substitutionResults:
		if got != nil {
			t.Fatalf("substitution failed before queued delete: %v", got)
		}
	case <-ctx.Done():
		t.Fatalf("substitution did not finish after slot lock release: %v", ctx.Err())
	}
	select {
	case got := <-deleteResults:
		if !errors.Is(got, ErrTimetableHistoryProtected) {
			t.Fatalf("queued timetable-entry delete error=%v; want %v", got, ErrTimetableHistoryProtected)
		}
	case <-ctx.Done():
		t.Fatalf("timetable-entry delete did not finish after substitution commit: %v", ctx.Err())
	}

	var entryCount, activeSubstitutionCount, deleteAuditCount, substitutionAuditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id=$1 AND id=$2`,
		schoolID, entryID).Scan(&entryCount); err != nil {
		t.Fatalf("verify recurring entry remains: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2 AND status='active' AND cover_date=$3::date`,
		schoolID, entryID, coverDate).Scan(&activeSubstitutionCount); err != nil {
		t.Fatalf("verify committed active substitution: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='school.timetable.entry.deleted' AND resource_id=$2`,
		schoolID, fmt.Sprint(entryID)).Scan(&deleteAuditCount); err != nil {
		t.Fatalf("verify no delete audit was written: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='staff.substitution.assigned' AND resource_type='staff_substitution'
		  AND metadata->>'timetable_entry_id'=$2`,
		schoolID, fmt.Sprint(entryID)).Scan(&substitutionAuditCount); err != nil {
		t.Fatalf("verify substitution audit: %v", err)
	}
	if entryCount != 1 || activeSubstitutionCount != 1 || deleteAuditCount != 0 || substitutionAuditCount != 1 {
		t.Fatalf("final state entry=%d active_substitution=%d delete_audits=%d substitution_audits=%d; want 1,1,0,1",
			entryCount, activeSubstitutionCount, deleteAuditCount, substitutionAuditCount)
	}
}


func TestSubstitutionCreationSerializesWithTimetableEntryUpdatePostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).
		Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to integration actor: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	schoolToday, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	daysUntilMonday := (int(time.Monday) - int(schoolToday.Weekday()) + 7) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	coverDate := schoolToday.AddDate(0, 0, daysUntilMonday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Substitution Entry Update Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Substitution Entry Update Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Substitution Entry Update Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Entry Update Race Period',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	var updatedPeriodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,2,'Entry Update Race Target Period',TIME '10:00',TIME '10:40') RETURNING id`,
		schoolID, yearID).Scan(&updatedPeriodID); err != nil {
		t.Fatalf("create target update period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "sur-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, code+"-"+suffix, "Entry Update Race "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	originalTeacherID := createTeacher("original", "SUR-ORIG")
	substituteTeacherID := createTeacher("substitute", "SUR-SUB")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{originalTeacherID, substituteTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var substituteAssignmentID int64
	if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, substituteTeacherID, actorPrincipalID).Scan(&substituteAssignmentID); err != nil {
		t.Fatalf("create substitute teacher-subject assignment: %v", err)
	}
	var originalAssignmentID int64
	if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID, actorPrincipalID).Scan(&originalAssignmentID); err != nil {
		t.Fatalf("create original teacher-subject assignment: %v", err)
	}
	if substituteAssignmentID <= 0 || originalAssignmentID <= 0 {
		t.Fatalf("teacher assignment IDs must be positive: substitute=%d original=%d", substituteAssignmentID, originalAssignmentID)
	}
	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID,
		originalAssignmentID, periodID, actorPrincipalID).Scan(&entryID); err != nil {
		t.Fatalf("create recurring timetable entry: %v", err)
	}

	// Hold the exact V61 substitute/day/period advisory key. Substitution
	// creation must first lock the recurring entry, then wait on this key.
	lockText := fmt.Sprintf("%d:%d:1:%d", schoolID, substituteTeacherID, periodID)
	var lockKey int64
	if err := pool.QueryRow(ctx, `SELECT hashtextextended($1,0)`, lockText).Scan(&lockKey); err != nil {
		t.Fatalf("compute substitute slot lock: %v", err)
	}
	barrierConn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire slot-lock barrier connection: %v", err)
	}
	defer barrierConn.Release()
	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_lock($1)`, lockKey); err != nil {
		t.Fatalf("hold substitute slot lock: %v", err)
	}
	barrierHeld := true
	defer func() {
		if barrierHeld {
			_, _ = barrierConn.Exec(context.Background(), `SELECT pg_advisory_unlock($1)`, lockKey)
		}
	}()

	substitutionResults := make(chan error, 1)
	go func() {
		_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
			ctx, actorPrincipalID, schoolID, entryID, originalTeacherID,
			substituteTeacherID, coverDate, nil, "Race with timetable entry update",
		)
		substitutionResults <- createErr
	}()

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_locks
			WHERE locktype='advisory' AND NOT granted AND objsubid=1
			AND classid=(($1::bigint >> 32) & 4294967295)::oid
			AND objid=($1::bigint & 4294967295)::oid`, lockKey).Scan(&waiting); err != nil {
			t.Fatalf("inspect substitution slot-lock waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("substitution did not reach the held slot lock; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	updateResults := make(chan error, 1)
	go func() {
		_, updateErr := NewAcademicRepository(pool).SaveTimetableEntry(
			ctx, actorPrincipalID, schoolID, entryID, yearID, sectionID, subjectID,
			substituteTeacherID, substituteAssignmentID, updatedPeriodID, 2, nil,
		)
		updateResults <- updateErr
	}()

	// The UPDATE must queue on the entry row already owned by V61 before the
	// slot barrier is released. This establishes the interleaving, not a sleep.
	deadline = time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%UPDATE timetable_entries SET section_id%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect timetable-entry update waiter: %v", err)
		}
		if waiting == 1 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("timetable-entry update did not queue behind substitution; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if _, err := barrierConn.Exec(ctx, `SELECT pg_advisory_unlock($1)`, lockKey); err != nil {
		t.Fatalf("release substitute slot lock: %v", err)
	}
	barrierHeld = false

	select {
	case got := <-substitutionResults:
		if got != nil {
			t.Fatalf("substitution failed before queued update: %v", got)
		}
	case <-ctx.Done():
		t.Fatalf("substitution did not finish after slot lock release: %v", ctx.Err())
	}
	select {
	case got := <-updateResults:
		if !errors.Is(got, ErrTimetableSubstitutionConflict) {
			t.Fatalf("queued timetable-entry update error=%v; want %v", got, ErrTimetableSubstitutionConflict)
		}
	case <-ctx.Done():
		t.Fatalf("timetable-entry update did not finish after substitution commit: %v", ctx.Err())
	}

	var entryCount, activeSubstitutionCount, deleteAuditCount, substitutionAuditCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries WHERE school_id=$1 AND id=$2`,
		schoolID, entryID).Scan(&entryCount); err != nil {
		t.Fatalf("verify recurring entry remains: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2 AND status='active' AND cover_date=$3::date`,
		schoolID, entryID, coverDate).Scan(&activeSubstitutionCount); err != nil {
		t.Fatalf("verify committed active substitution: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='school.timetable.entry.updated' AND resource_id=$2`,
		schoolID, fmt.Sprint(entryID)).Scan(&deleteAuditCount); err != nil {
		t.Fatalf("verify no update audit was written: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='staff.substitution.assigned' AND resource_type='staff_substitution'
		  AND metadata->>'timetable_entry_id'=$2`,
		schoolID, fmt.Sprint(entryID)).Scan(&substitutionAuditCount); err != nil {
		t.Fatalf("verify substitution audit: %v", err)
	}
	var persistedTeacherID, persistedPeriodID int64
	if err := pool.QueryRow(ctx, `SELECT teacher_principal_id,period_id FROM timetable_entries
		WHERE school_id=$1 AND id=$2`, schoolID, entryID).Scan(&persistedTeacherID, &persistedPeriodID); err != nil {
		t.Fatalf("verify recurring entry assignment unchanged: %v", err)
	}
	if entryCount != 1 || activeSubstitutionCount != 1 || deleteAuditCount != 0 ||
		substitutionAuditCount != 1 || persistedTeacherID != originalTeacherID || persistedPeriodID != periodID {
		t.Fatalf("final state entry=%d active_substitution=%d update_audits=%d substitution_audits=%d teacher=%d period=%d; want 1,1,0,1,%d,%d",
			entryCount, activeSubstitutionCount, deleteAuditCount, substitutionAuditCount,
			persistedTeacherID, persistedPeriodID, originalTeacherID, periodID)
	}
}


// TestTimetableEntryUpdateBeforeSubstitutionCreationRejectsStaleEntryPostgresIntegration
// commits a recurring-entry update before a substitution request using the old
// teacher identity. The later request must re-read the current entry and reject
// the stale identity without creating substitution history or audit records.
func TestTimetableEntryUpdateBeforeSubstitutionCreationRejectsStaleEntryPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).
		Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to integration actor: %v", err)
	}

	suffix := fmt.Sprintf("%08x", uint32(time.Now().UnixNano()))
	now := time.Now()
	_, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	var yearID, classID, sectionID, subjectID, oldPeriodID, newPeriodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Stale Substitution Request "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Stale Substitution Request "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Stale Substitution Request "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	for _, item := range []struct {
		number int
		name string
		start string
		end string
		target *int64
	}{
		{1, "Original Period", "09:00", "09:40", &oldPeriodID},
		{2, "Updated Period", "10:00", "10:40", &newPeriodID},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
			(school_id,academic_year_id,period_number,name,starts_at,ends_at)
			VALUES($1,$2,$3,$4,$5::time,$6::time) RETURNING id`,
			schoolID, yearID, item.number, item.name, item.start, item.end).Scan(item.target); err != nil {
			t.Fatalf("create %s: %v", item.name, err)
		}
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "stale-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, code+"-"+suffix, "Stale Request "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	originalTeacherID := createTeacher("original", "STR-ORIG")
	updatedTeacherID := createTeacher("updated", "STR-UPD")
	substituteTeacherID := createTeacher("substitute", "STR-SUB")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{originalTeacherID, updatedTeacherID, substituteTeacherID} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	createAssignment := func(teacherID int64) int64 {
		t.Helper()
		var assignmentID int64
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			schoolID, yearID, sectionID, subjectID, teacherID, actorPrincipalID).Scan(&assignmentID); err != nil {
			t.Fatalf("create assignment for teacher %d: %v", teacherID, err)
		}
		return assignmentID
	}
	originalAssignmentID := createAssignment(originalTeacherID)
	updatedAssignmentID := createAssignment(updatedTeacherID)
	_ = createAssignment(substituteTeacherID)

	var entryID int64
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
		(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
		 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		schoolID, yearID, sectionID, subjectID, originalTeacherID,
		originalAssignmentID, oldPeriodID, actorPrincipalID).Scan(&entryID); err != nil {
		t.Fatalf("create recurring timetable entry: %v", err)
	}

	updated, err := NewAcademicRepository(pool).SaveTimetableEntry(
		ctx, actorPrincipalID, schoolID, entryID, yearID, sectionID, subjectID,
		updatedTeacherID, updatedAssignmentID, newPeriodID, 2, nil,
	)
	if err != nil {
		t.Fatalf("commit recurring-entry update before stale substitution request: %v", err)
	}
	if updated == nil || updated.TeacherPrincipalID != updatedTeacherID ||
		updated.TeacherSubjectAssignmentID != updatedAssignmentID ||
		updated.PeriodID != newPeriodID || updated.DayOfWeek != 2 {
		t.Fatalf("updated entry=%+v; want updated teacher, assignment, period and weekday", updated)
	}

	// This is the stale request payload captured before the recurring-entry
	// update. The repository must not attach it to the newly assigned entry.
	_, createErr := NewAcademicRepository(pool).CreateStaffSubstitution(
		ctx, actorPrincipalID, schoolID, entryID, originalTeacherID,
		substituteTeacherID, schoolTodayDate, nil, "Stale request after timetable update",
	)
	if !errors.Is(createErr, ErrStaffSubstitutionNotFound) {
		t.Fatalf("stale substitution request error=%v; want %v", createErr, ErrStaffSubstitutionNotFound)
	}

	var persistedTeacherID, persistedAssignmentID, persistedPeriodID int64
	var persistedWeekday int
	if err := pool.QueryRow(ctx, `SELECT teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week
		FROM timetable_entries WHERE school_id=$1 AND id=$2`, schoolID, entryID).
		Scan(&persistedTeacherID, &persistedAssignmentID, &persistedPeriodID, &persistedWeekday); err != nil {
		t.Fatalf("verify updated recurring entry: %v", err)
	}
	var substitutionRows, substitutionAudits, updateAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM staff_substitutions
		WHERE school_id=$1 AND timetable_entry_id=$2`, schoolID, entryID).Scan(&substitutionRows); err != nil {
		t.Fatalf("verify no stale substitution row: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='staff.substitution.assigned'
		  AND metadata->>'timetable_entry_id'=$2`, schoolID, fmt.Sprint(entryID)).Scan(&substitutionAudits); err != nil {
		t.Fatalf("verify no stale substitution audit: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM audit_events
		WHERE school_id=$1 AND action='school.timetable.entry.updated'
		  AND resource_type='timetable_entry' AND resource_id=$2`,
		schoolID, fmt.Sprint(entryID)).Scan(&updateAudits); err != nil {
		t.Fatalf("verify committed entry-update audit: %v", err)
	}
	if persistedTeacherID != updatedTeacherID || persistedAssignmentID != updatedAssignmentID ||
		persistedPeriodID != newPeriodID || persistedWeekday != 2 ||
		substitutionRows != 0 || substitutionAudits != 0 || updateAudits != 1 {
		t.Fatalf("final state teacher=%d assignment=%d period=%d weekday=%d substitutions=%d substitution_audits=%d update_audits=%d; want updated entry, no substitution history and one update audit",
			persistedTeacherID, persistedAssignmentID, persistedPeriodID, persistedWeekday,
			substitutionRows, substitutionAudits, updateAudits)
	}
}


// TestConcurrentTeacherAssignmentEndsSerializeOnSharedReplacementAssignmentPostgresIntegration
// proves that two different source assignments can safely reuse one ongoing
// replacement assignment. The barrier forces both transactions to hold their
// own source/entry locks while queuing on the same replacement row.
func TestConcurrentTeacherAssignmentEndsSerializeOnSharedReplacementAssignmentPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	var actorPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, actorUserID).
		Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin integration actor: %v", err)
	}
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx
	var schoolAdminRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='school_admin' AND is_system=TRUE`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorPrincipalID, schoolAdminRoleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role: %v", err)
	}

	suffix := fmt.Sprintf("%x", time.Now().UnixNano())
	now := time.Now()
	_, schoolTodayDate := integrationSchoolCalendarDateAt(t, ctx, now)
	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Shared Replacement Assignment Race "+suffix, schoolTodayDate).Scan(&yearID); err != nil {
		t.Fatalf("create race academic year: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO classes(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Shared Replacement Assignment Race "+suffix).Scan(&classID); err != nil {
		t.Fatalf("create race class: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'A') RETURNING id`, schoolID, yearID, classID).Scan(&sectionID); err != nil {
		t.Fatalf("create race section: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO subjects(school_id,name)
		VALUES($1,$2) RETURNING id`, schoolID, "Shared Replacement Assignment Race "+suffix).Scan(&subjectID); err != nil {
		t.Fatalf("create race subject: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO timetable_periods
		(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Shared Replacement Assignment Period',TIME '09:00',TIME '09:40') RETURNING id`,
		schoolID, yearID).Scan(&periodID); err != nil {
		t.Fatalf("create race period: %v", err)
	}

	createTeacher := func(label, code string) int64 {
		t.Helper()
		var principalID int64
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,
			schoolID, "sra-"+label+"-"+suffix).Scan(&principalID); err != nil {
			t.Fatalf("create %s teacher account: %v", label, err)
		}
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,
			principalID, schoolID, code+"-"+suffix, "Shared Replacement "+label); err != nil {
			t.Fatalf("create %s teacher profile: %v", label, err)
		}
		return principalID
	}
	sourceTeacherA := createTeacher("source-a", "SRA-A")
	sourceTeacherB := createTeacher("source-b", "SRA-B")
	replacementTeacher := createTeacher("replacement", "SRA-REPL")

	var teacherRoleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1
		AND principal_type='staff' AND scope_type='school'
		AND role_key='teacher' AND is_system=TRUE`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load system Teacher role: %v", err)
	}
	for _, principalID := range []int64{sourceTeacherA, sourceTeacherB, replacementTeacher} {
		if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by)
			VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, principalID, teacherRoleID, actorPrincipalID); err != nil {
			t.Fatalf("grant Teacher role to %d: %v", principalID, err)
		}
	}

	var assignmentA, assignmentB, replacementAssignment int64
	for _, item := range []struct {
		teacherID int64
		target *int64
	}{
		{sourceTeacherA, &assignmentA},
		{sourceTeacherB, &assignmentB},
		{replacementTeacher, &replacementAssignment},
	} {
		if err := pool.QueryRow(ctx, `INSERT INTO teacher_subject_assignments
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,
			schoolID, yearID, sectionID, subjectID, item.teacherID, actorPrincipalID).Scan(item.target); err != nil {
			t.Fatalf("create teacher-subject assignment for %d: %v", item.teacherID, err)
		}
	}

	entryIDs := make([]int64, 0, 2)
	for _, item := range []struct {
		teacherID, assignmentID int64
		day int
	}{
		{sourceTeacherA, assignmentA, 1},
		{sourceTeacherB, assignmentB, 2},
	} {
		var entryID int64
		if err := pool.QueryRow(ctx, `INSERT INTO timetable_entries
			(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,
			 teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9) RETURNING id`,
			schoolID, yearID, sectionID, subjectID, item.teacherID, item.assignmentID,
			periodID, item.day, actorPrincipalID).Scan(&entryID); err != nil {
			t.Fatalf("create source timetable entry for weekday %d: %v", item.day, err)
		}
		entryIDs = append(entryIDs, entryID)
	}

	// Hold the shared replacement row until both independent assignment-end
	// transactions have acquired their own source/entry rows and are waiting here.
	barrierConn, err := pool.Acquire(ctx)
	if err != nil {
		t.Fatalf("acquire shared replacement barrier: %v", err)
	}
	defer barrierConn.Release()
	barrierTx, err := barrierConn.Begin(ctx)
	if err != nil {
		t.Fatalf("begin shared replacement barrier: %v", err)
	}
	defer func() { _ = barrierTx.Rollback(context.Background()) }()
	var lockedReplacementID int64
	if err := barrierTx.QueryRow(ctx, `SELECT id FROM teacher_subject_assignments
		WHERE id=$1 AND school_id=$2 FOR UPDATE`, replacementAssignment, schoolID).Scan(&lockedReplacementID); err != nil {
		t.Fatalf("hold shared replacement assignment row: %v", err)
	}

	type endOutcome struct {
		result *EndTeacherSubjectAssignmentResult
		err error
	}
	results := make(chan endOutcome, 2)
	for i, assignmentID := range []int64{assignmentA, assignmentB} {
		entryID := entryIDs[i]
		go func(sourceAssignmentID, sourceEntryID int64) {
			result, endErr := NewAcademicRepository(pool).EndTeacherSubjectAssignmentWithResolutions(
				ctx, actorPrincipalID, schoolID, sourceAssignmentID, now,
				[]TeacherAssignmentTimetableResolution{{
					TimetableEntryID: sourceEntryID,
					ReplacementAssignmentID: &replacementAssignment,
				}},
			)
			results <- endOutcome{result: result, err: endErr}
		}(assignmentID, entryID)
	}

	deadline := time.Now().Add(10 * time.Second)
	for {
		var waiting int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM pg_stat_activity
			WHERE wait_event_type='Lock' AND query ILIKE '%SELECT a.teacher_principal_id%'`).Scan(&waiting); err != nil {
			t.Fatalf("inspect shared replacement assignment waiters: %v", err)
		}
		if waiting == 2 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("both assignment-end transactions did not queue on shared replacement row; waiters=%d", waiting)
		}
		time.Sleep(10 * time.Millisecond)
	}

	if err := barrierTx.Commit(ctx); err != nil {
		t.Fatalf("release shared replacement assignment row: %v", err)
	}
	for i := 0; i < 2; i++ {
		select {
		case got := <-results:
			if got.err != nil {
				t.Fatalf("concurrent assignment-end failed: %v", got.err)
			}
			if got.result == nil || got.result.ReplacedEntries != 1 || got.result.RemovedEntries != 0 {
				t.Fatalf("assignment-end result=%+v; want one replacement and no removals", got.result)
			}
		case <-ctx.Done():
			t.Fatalf("concurrent assignment-end did not finish after replacement lock release: %v", ctx.Err())
		}
	}

	var movedEntries int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM timetable_entries
		WHERE school_id=$1 AND id=ANY($2::bigint[])
		  AND teacher_principal_id=$3 AND teacher_subject_assignment_id=$4`,
		schoolID, entryIDs, replacementTeacher, replacementAssignment).Scan(&movedEntries); err != nil {
		t.Fatalf("verify both timetable entries use shared replacement: %v", err)
	}
	var endedAssignments, assignmentEndAudits, entryReplacementAudits int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM teacher_subject_assignments
		WHERE school_id=$1 AND id=ANY($2::bigint[]) AND effective_to=$3::date`,
		schoolID, []int64{assignmentA, assignmentB}, schoolTodayDate).Scan(&endedAssignments); err != nil {
		t.Fatalf("verify both source assignments ended: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE action='school.teacher_subject_assignment.ended'),
		count(*) FILTER (WHERE action='school.timetable.entry.reassigned_for_assignment_end')
		FROM audit_events WHERE school_id=$1 AND
		((resource_type='teacher_subject_assignment' AND resource_id=ANY($2::text[]))
		 OR (resource_type='timetable_entry' AND resource_id=ANY($3::text[])))`,
		schoolID,
		[]string{fmt.Sprint(assignmentA), fmt.Sprint(assignmentB)},
		[]string{fmt.Sprint(entryIDs[0]), fmt.Sprint(entryIDs[1])},
	).Scan(&assignmentEndAudits, &entryReplacementAudits); err != nil {
		t.Fatalf("verify assignment-end and entry-replacement audits: %v", err)
	}
	if movedEntries != 2 || endedAssignments != 2 || assignmentEndAudits != 2 || entryReplacementAudits != 2 {
		t.Fatalf("persisted shared replacement state moved=%d ended=%d assignment audits=%d entry audits=%d; want 2,2,2,2",
			movedEntries, endedAssignments, assignmentEndAudits, entryReplacementAudits)
	}
}
