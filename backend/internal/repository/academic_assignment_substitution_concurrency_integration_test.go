package repository

import (
	"context"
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
	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	nowIST := time.Now().In(time.FixedZone("IST", 5*60*60+30*60))
	todayIST := nowIST.Format("2006-01-02")
	daysUntilMonday := (int(time.Monday) - int(nowIST.Weekday()) + 7) % 7
	if daysUntilMonday == 0 {
		daysUntilMonday = 7
	}
	coverDate := nowIST.AddDate(0, 0, daysUntilMonday+14).Format("2006-01-02")

	var yearID, classID, sectionID, subjectID, periodID int64
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years
		(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,$3::date-30,$3::date+365,'active') RETURNING id`,
		schoolID, "Assignment Substitution Race "+suffix, todayIST).Scan(&yearID); err != nil {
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
			schoolID, "asrace-"+label+"-"+suffix).Scan(&principalID); err != nil {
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
			ctx, actorPrincipalID, schoolID, endingAssignmentID, nowIST,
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
