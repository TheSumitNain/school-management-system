package repository

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"strings"
	"testing"
	"time"

	"school-management-system/internal/schooltime"
	"github.com/jackc/pgx/v5/pgxpool"
)

type staffAttendanceIntegrationFixture struct {
	pool *pgxpool.Pool
	repo *StaffAttendanceRepository
	ctx context.Context
	schoolID int64
	actorID int64
	staffIDs []int64
}

func newStaffAttendanceIntegrationFixture(t *testing.T) *staffAttendanceIntegrationFixture {
	t.Helper()
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	var actorID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id, school_id FROM users WHERE id=$1`, userID).Scan(&actorID, &schoolID); err != nil { t.Fatalf("load attendance actor: %v", err) }
	// Configure a known tenant zone so repository writes exercise the
	// authenticated-calendar contract used by production handlers.
	if _, err := pool.Exec(ctx, `UPDATE public.schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure attendance fixture timezone: %v", err)
	}
	calendar, err := schooltime.NewCalendar("Asia/Kolkata")
	if err != nil { t.Fatalf("create attendance fixture calendar: %v", err) }
	ctx, err = schooltime.WithCalendar(ctx, calendar)
	if err != nil { t.Fatalf("attach attendance fixture calendar: %v", err) }
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	var roleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND principal_type='staff' AND scope_type='school' AND is_system=TRUE`, schoolID).Scan(&roleID); err != nil { t.Fatalf("load School Admin role: %v", err) }
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, actorID, roleID, platformAdminID); err != nil { t.Fatalf("grant School Admin role: %v", err) }
	suffix := fmt.Sprint(time.Now().UnixNano())
	if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number) VALUES($1,$2,$3,'Attendance Admin','Administrator','9876543210')`, actorID, schoolID, "ATT-ADMIN-"+suffix); err != nil { t.Fatalf("create attendance actor profile: %v", err) }
	f := &staffAttendanceIntegrationFixture{pool: pool, repo: NewStaffAttendanceRepository(pool), ctx: ctx, schoolID: schoolID, actorID: actorID}
	for i := 0; i < 2; i++ {
		var staffID int64
		username := fmt.Sprintf("att-%d-%d", time.Now().UnixNano(), i)
		if err := pool.QueryRow(ctx, `INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`, schoolID, username).Scan(&staffID); err != nil { t.Fatalf("create attendance staff account: %v", err) }
		if _, err := pool.Exec(ctx, `INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number) VALUES($1,$2,$3,$4,'Teacher','9876543211')`, staffID, schoolID, fmt.Sprintf("ATT-%d-%d", time.Now().UnixNano(), i), fmt.Sprintf("Attendance Staff %d", i)); err != nil { t.Fatalf("create attendance staff profile: %v", err) }
		f.staffIDs = append(f.staffIDs, staffID)
	}
	return f
}


func TestStaffAttendanceWriteRequiresAuthenticatedSchoolCalendarPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse attendance date: %v", err) }

	_, err = f.repo.Mark(context.Background(), f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil)
	if !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
		t.Fatalf("write without authenticated calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
	}

	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count rows after missing-calendar rejection: %v", err)
	}
	if records != 0 { t.Fatalf("rows after missing-calendar rejection=%d; want 0", records) }
}


func TestAllStaffAttendanceWritePathsRequireAuthenticatedSchoolCalendarPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse attendance date: %v", err) }

	tests := []struct {
		name string
		write func() error
	}{
		{name: "Mark", write: func() error { _, err := f.repo.Mark(ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil); return err }},
		{name: "MarkLeave", write: func() error { _, err := f.repo.MarkLeave(ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "CL", "full_day", nil, nil); return err }},
		{name: "UpdateLeave", write: func() error { _, err := f.repo.UpdateLeave(ctx, f.actorID, f.schoolID, 999999999, "CL", "full_day", nil, nil); return err }},
		{name: "Update", write: func() error { _, err := f.repo.Update(ctx, f.actorID, f.schoolID, 999999999, "present", nil); return err }},
		{name: "MarkBulk", write: func() error { _, err := f.repo.MarkBulk(ctx, f.actorID, f.schoolID, f.staffIDs, day, "present", nil); return err }},
		{name: "MarkBulkMixed", write: func() error { _, err := f.repo.MarkBulkMixed(ctx, f.actorID, f.schoolID, []StaffAttendanceBulkEntry{{StaffPrincipalID:f.staffIDs[0],Status:"present"}}, day); return err }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.write(); !errors.Is(err, ErrSchoolTimezoneNotConfigured) {
				t.Fatalf("write without authenticated calendar error=%v; want ErrSchoolTimezoneNotConfigured", err)
			}
		})
	}
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, day.Format("2006-01-02")).Scan(&records); err != nil {
		t.Fatalf("count rows after missing-calendar rejections: %v", err)
	}
	if records != 0 { t.Fatalf("attendance rows after missing-calendar rejections=%d; want 0", records) }
}

func TestStaffAttendanceWriteRejectsStaleAuthenticatedTimezonePostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse attendance date: %v", err) }
	if _, err := f.pool.Exec(f.ctx, `UPDATE public.schools SET timezone='Asia/Dubai' WHERE id=$1`, f.schoolID); err != nil {
		t.Fatalf("change school timezone during stale-session test: %v", err)
	}

	_, err = f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil)
	if !errors.Is(err, ErrSchoolTimezoneChanged) {
		t.Fatalf("write with stale authenticated timezone error=%v; want ErrSchoolTimezoneChanged", err)
	}
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count rows after stale-timezone rejection: %v", err)
	}
	if records != 0 { t.Fatalf("rows after stale-timezone rejection=%d; want 0", records) }
}

func TestStaffAttendanceRejectsDatesAfterEmploymentEndDatePostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	today, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }
	finalWorkingDate := today.AddDate(0, 0, -1)
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE staff_profiles
		   SET employment_end_date=$3::date, employment_end_reason='relieved'
		 WHERE school_id=$1 AND principal_id=$2
	`, f.schoolID, f.staffIDs[0], finalWorkingDate.Format("2006-01-02")); err != nil {
		t.Fatalf("set inclusive final working date: %v", err)
	}
	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], today, "present", nil); !errors.Is(err, ErrStaffAttendanceAfterEmploymentEndDate) {
		t.Fatalf("individual attendance after employment end error=%v; want ErrStaffAttendanceAfterEmploymentEndDate", err)
	}
	if created, err := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, today, "present", nil); !errors.Is(err, ErrStaffAttendanceAfterEmploymentEndDate) || created != 0 {
		t.Fatalf("bulk attendance after employment end created=%d error=%v; want zero and ErrStaffAttendanceAfterEmploymentEndDate", created, err)
	}
	mixedCreated, mixedErr := f.repo.MarkBulkMixed(f.ctx, f.actorID, f.schoolID, []StaffAttendanceBulkEntry{
		{StaffPrincipalID: f.staffIDs[0], Status: "present"},
		{StaffPrincipalID: f.staffIDs[1], Status: "present"},
	}, today)
	if !errors.Is(mixedErr, ErrStaffAttendanceAfterEmploymentEndDate) || mixedCreated != 0 {
		t.Fatalf("mixed bulk attendance after employment end created=%d error=%v; want zero and ErrStaffAttendanceAfterEmploymentEndDate", mixedCreated, mixedErr)
	}
	var records int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT COUNT(*) FROM staff_attendance_records
		 WHERE school_id=$1 AND attendance_date=$2::date
	`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count attendance after rejected employment-end writes: %v", err)
	}
	if records != 0 { t.Fatalf("attendance rows after rejected employment-end writes=%d; want 0", records) }
}

func TestStaffAttendanceBulkMarkIsAtomicAndAuditedPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }
	created, err := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, day, "present", nil)
	if err != nil { t.Fatalf("bulk attendance mark: %v", err) }
	if created != len(f.staffIDs) { t.Fatalf("created=%d want=%d", created, len(f.staffIDs)) }
	var records, audits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=ANY($2::bigint[]) AND attendance_date=$3::date`, f.schoolID, f.staffIDs, schooltime.TodayDate()).Scan(&records); err != nil { t.Fatalf("count bulk attendance records: %v", err) }
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.marked' AND metadata->>'bulk'='true' AND metadata->>'attendance_date'=$3`, f.schoolID, f.actorID, schooltime.TodayDate()).Scan(&audits); err != nil { t.Fatalf("count bulk attendance audit events: %v", err) }
	if records != len(f.staffIDs) || audits != len(f.staffIDs) { t.Fatalf("bulk records=%d audits=%d want=%d each", records, audits, len(f.staffIDs)) }
}

func TestStaffAttendanceBulkMarkRollsBackWhenAuditFailsPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }
	triggerName := fmt.Sprintf("reject_attendance_audit_%d", time.Now().UnixNano())
	functionName := triggerName + "_fn"
	if _, err := f.pool.Exec(f.ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $attendance_audit_failure$
		BEGIN
			IF NEW.action = 'school.staff_attendance.marked' THEN RAISE EXCEPTION 'forced attendance audit failure'; END IF;
			RETURN NEW;
		END;
		$attendance_audit_failure$;
	`, functionName)); err != nil { t.Fatalf("create attendance audit failure function: %v", err) }
	if _, err := f.pool.Exec(f.ctx, fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s()", triggerName, functionName)); err != nil { t.Fatalf("create attendance audit failure trigger: %v", err) }
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON audit_events", triggerName))
		_, _ = f.pool.Exec(context.Background(), fmt.Sprintf("DROP FUNCTION IF EXISTS %s()", functionName))
	})
	_, err = f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, day, "present", nil)
	if err == nil { t.Fatal("bulk attendance mark succeeded despite forced audit failure") }
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=ANY($2::bigint[]) AND attendance_date=$3::date`, f.schoolID, f.staffIDs, schooltime.TodayDate()).Scan(&records); err != nil { t.Fatalf("count records after failed bulk mark: %v", err) }
	if records != 0 { t.Fatalf("records after failed audit=%d want=0", records) }
}

func TestStaffAttendanceBulkMarkRejectsDuplicateTargetsBeforeWritesPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }
	_, err = f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, []int64{f.staffIDs[0], f.staffIDs[0]}, day, "present", nil)
	if !errors.Is(err, ErrInvalidStaffAttendance) { t.Fatalf("duplicate target error=%v want ErrInvalidStaffAttendance", err) }
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil { t.Fatalf("count records after duplicate-target rejection: %v", err) }
	if records != 0 { t.Fatalf("records after duplicate-target rejection=%d want=0", records) }
}

func TestStaffAttendanceBulkMarkRollsBackWhenAnyTargetIsInvalidPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }

	_, err = f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, []int64{f.staffIDs[0], 9_999_999_999}, day, "present", nil)
	if !errors.Is(err, ErrStaffAttendanceNotFound) {
		t.Fatalf("invalid target error=%v want ErrStaffAttendanceNotFound", err)
	}
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count records after invalid-target rollback: %v", err)
	}
	if records != 0 { t.Fatalf("records after invalid-target rollback=%d want=0", records) }
}

func TestStaffAttendanceConcurrentBulkMarksSkipAlreadyMarkedRowsPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }

	start := make(chan struct{})
	type result struct { created int; err error }
	results := make(chan result, 2)
	var wg sync.WaitGroup
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			created, markErr := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, day, "present", nil)
			results <- result{created: created, err: markErr}
		}()
	}
	close(start)
	wg.Wait()
	close(results)

	totalCreated := 0
	for result := range results {
		if result.err != nil {
			t.Fatalf("concurrent bulk mark returned error instead of skipping existing rows: %v", result.err)
		}
		totalCreated += result.created
	}
	if totalCreated != len(f.staffIDs) {
		t.Fatalf("concurrent bulk created=%d; want exactly %d total new records", totalCreated, len(f.staffIDs))
	}

	var records, audits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=ANY($2::bigint[]) AND attendance_date=$3::date`, f.schoolID, f.staffIDs, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count records after concurrent bulk marks: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.marked' AND metadata->>'bulk'='true' AND metadata->>'attendance_date'=$3`, f.schoolID, f.actorID, schooltime.TodayDate()).Scan(&audits); err != nil {
		t.Fatalf("count audits after concurrent bulk marks: %v", err)
	}
	if records != len(f.staffIDs) || audits != len(f.staffIDs) {
		t.Fatalf("records=%d audits=%d want=%d each; concurrent duplicate attempts must be skipped", records, audits, len(f.staffIDs))
	}
}

func installStaffAttendanceAuditFailure(t *testing.T, f *staffAttendanceIntegrationFixture, action string) {
	t.Helper()
	triggerName := fmt.Sprintf("reject_attendance_audit_%d", time.Now().UnixNano())
	functionName := triggerName + "_fn"
	if _, err := f.pool.Exec(f.ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $attendance_audit_failure$
		BEGIN
			IF NEW.action = '%s' THEN RAISE EXCEPTION 'forced attendance audit failure'; END IF;
			RETURN NEW;
		END;
		$attendance_audit_failure$;
	`, functionName, action)); err != nil {
		t.Fatalf("create attendance audit failure function for %s: %v", action, err)
	}
	if _, err := f.pool.Exec(f.ctx, fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s()", triggerName, functionName)); err != nil {
		t.Fatalf("create attendance audit failure trigger for %s: %v", action, err)
	}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON audit_events", triggerName))
		_, _ = f.pool.Exec(context.Background(), fmt.Sprintf("DROP FUNCTION IF EXISTS %s()", functionName))
	})
}

func TestStaffAttendanceSingleMarkRollsBackWhenAuditFailsPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school date: %v", err)
	}
	installStaffAttendanceAuditFailure(t, f, "school.staff_attendance.marked")

	_, err = f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil)
	if err == nil {
		t.Fatal("single attendance mark succeeded despite forced audit failure")
	}
	var records, audits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, f.schoolID, f.staffIDs[0], schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count attendance rows after failed mark: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.marked' AND resource_type='staff_attendance_record'`, f.schoolID, f.actorID).Scan(&audits); err != nil {
		t.Fatalf("count attendance audits after failed mark: %v", err)
	}
	if records != 0 || audits != 0 {
		t.Fatalf("failed single mark left records=%d audits=%d; want both zero", records, audits)
	}
}

func TestStaffAttendanceUpdateRollsBackWhenAuditFailsPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school date: %v", err)
	}
	remarks := "original attendance remark"
	created, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", &remarks)
	if err != nil {
		t.Fatalf("create baseline attendance record: %v", err)
	}
	if created == nil || created.ID == nil {
		t.Fatal("baseline attendance mark returned no record ID")
	}
	installStaffAttendanceAuditFailure(t, f, "school.staff_attendance.updated")

	updatedRemarks := "attempted correction"
	_, err = f.repo.Update(f.ctx, f.actorID, f.schoolID, *created.ID, "absent", &updatedRemarks)
	if err == nil {
		t.Fatal("attendance update succeeded despite forced audit failure")
	}
	var status string
	var persistedRemarks *string
	if err := f.pool.QueryRow(f.ctx, `SELECT status, remarks FROM staff_attendance_records WHERE id=$1 AND school_id=$2`, *created.ID, f.schoolID).Scan(&status, &persistedRemarks); err != nil {
		t.Fatalf("read attendance row after failed update: %v", err)
	}
	if status != "present" || persistedRemarks == nil || *persistedRemarks != remarks {
		t.Fatalf("failed update changed attendance row: status=%q remarks=%v; want status=present and original remark", status, persistedRemarks)
	}
	var audits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.updated' AND resource_id=$3`, f.schoolID, f.actorID, fmt.Sprint(*created.ID)).Scan(&audits); err != nil {
		t.Fatalf("count update audit events after failed update: %v", err)
	}
	if audits != 0 {
		t.Fatalf("failed update wrote %d audit events; want zero", audits)
	}
}

func TestStaffAttendanceDailyAndMonthlyReadsAreSchoolScopedPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school date: %v", err)
	}
	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil); err != nil {
		t.Fatalf("mark attendance for read verification: %v", err)
	}

	daily, err := f.repo.ListDaily(f.ctx, f.actorID, f.schoolID, day)
	if err != nil {
		t.Fatalf("list daily attendance: %v", err)
	}
	foundDaily := false
	for _, item := range daily {
		if item.StaffPrincipalID == f.staffIDs[0] {
			foundDaily = true
			if item.Status == nil || *item.Status != "present" {
				t.Fatalf("daily attendance status=%v want present", item.Status)
			}
		}
	}
	if !foundDaily {
		t.Fatal("daily attendance omitted the active staff member with a marked record")
	}

    dailyPage1, dailyTotal, err := f.repo.ListDailyPage(f.ctx, f.actorID, f.schoolID, day, 1, 0)
    if err != nil || dailyTotal != 3 || len(dailyPage1) != 1 { t.Fatalf("daily first page rows=%d total=%d err=%v; want 1 and 3",len(dailyPage1),dailyTotal,err) }
    dailyPage2, dailyTotal2, err := f.repo.ListDailyPage(f.ctx, f.actorID, f.schoolID, day, 1, 1)
    if err != nil || dailyTotal2 != dailyTotal || len(dailyPage2) != 1 || dailyPage1[0].StaffPrincipalID == dailyPage2[0].StaffPrincipalID {
        t.Fatalf("daily second page rows=%d total=%d first=%d err=%v; expected distinct row and stable total",len(dailyPage2),dailyTotal2,dailyPage1[0].StaffPrincipalID,err)
    }
    filteredDaily, filteredTotal, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, day,
        StaffAttendanceDailyFilter{Search: "Attendance Staff 1", Status: "unmarked"}, 10, 0)
    if err != nil || filteredTotal != 1 || len(filteredDaily) != 1 ||
        filteredDaily[0].StaffPrincipalID != f.staffIDs[1] || filteredDaily[0].Status != nil {
        t.Fatalf("search + unmarked daily filter rows=%+v total=%d err=%v; want only the matching unmarked staff", filteredDaily, filteredTotal, err)
    }
    markedDaily, markedTotal, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, day,
        StaffAttendanceDailyFilter{Status: "present"}, 10, 0)
    if err != nil || markedTotal != 1 || len(markedDaily) != 1 ||
        markedDaily[0].StaffPrincipalID != f.staffIDs[0] || markedDaily[0].Status == nil || *markedDaily[0].Status != "present" {
        t.Fatalf("present daily filter rows=%+v total=%d err=%v; want only the marked-present staff", markedDaily, markedTotal, err)
    }

	monthly, err := f.repo.ListMonthly(f.ctx, f.actorID, f.schoolID, day)
	if err != nil {
		t.Fatalf("list monthly attendance: %v", err)
	}
	foundMonthly := false
	for _, item := range monthly {
		if item.StaffPrincipalID == f.staffIDs[0] {
			foundMonthly = true
			if item.PresentDays != 1 || item.AbsentDays != 0 {
				t.Fatalf("monthly totals present=%d absent=%d; want 1 and 0", item.PresentDays, item.AbsentDays)
			}
		}
	}
	if !foundMonthly {
		t.Fatal("monthly attendance omitted the active staff member with a marked record")
	}

    monthlyPage1, monthlyTotal, err := f.repo.ListMonthlyPage(f.ctx, f.actorID, f.schoolID, day, 1, 0)
    if err != nil || monthlyTotal != 3 || len(monthlyPage1) != 1 { t.Fatalf("monthly first page rows=%d total=%d err=%v; want 1 and 3",len(monthlyPage1),monthlyTotal,err) }
    monthlyPage2, monthlyTotal2, err := f.repo.ListMonthlyPage(f.ctx, f.actorID, f.schoolID, day, 1, 1)
    if err != nil || monthlyTotal2 != monthlyTotal || len(monthlyPage2) != 1 || monthlyPage1[0].StaffPrincipalID == monthlyPage2[0].StaffPrincipalID {
        t.Fatalf("monthly second page rows=%d total=%d first=%d err=%v; expected distinct row and stable total",len(monthlyPage2),monthlyTotal2,monthlyPage1[0].StaffPrincipalID,err)
    }

	otherSchoolID := f.schoolID + 9_000_000
	if _, err := f.repo.ListDaily(f.ctx, f.actorID, otherSchoolID, day); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("cross-school daily read error=%v want ErrStaffAttendanceAccessDenied", err)
	}
	if _, err := f.repo.ListMonthly(f.ctx, f.actorID, otherSchoolID, day); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("cross-school monthly read error=%v want ErrStaffAttendanceAccessDenied", err)
	}

	// Read isolation alone is insufficient: a caller with legitimate
	// home-school permissions must not forge another school ID on writes.
	if _, err := f.repo.Mark(f.ctx, f.actorID, otherSchoolID, f.staffIDs[1], day, "absent", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("cross-school single mark error=%v want access denied", err)
	}
	if count, err := f.repo.MarkBulk(f.ctx, f.actorID, otherSchoolID, f.staffIDs, day.AddDate(0, 0, -1), "absent", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) || count != 0 {
		t.Fatalf("cross-school bulk mark count=%d error=%v want zero and access denied", count, err)
	}
	var attendanceID int64
	if err := f.pool.QueryRow(f.ctx, `SELECT id FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, f.schoolID, f.staffIDs[0], day.Format("2006-01-02")).Scan(&attendanceID); err != nil {
		t.Fatalf("load existing attendance for cross-school update: %v", err)
	}
	if _, err := f.repo.Update(f.ctx, f.actorID, otherSchoolID, attendanceID, "absent", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("cross-school attendance update error=%v want access denied", err)
	}
	var forgedWriteCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date AND status='absent'`, f.schoolID, day.AddDate(0, 0, -1).Format("2006-01-02")).Scan(&forgedWriteCount); err != nil {
		t.Fatalf("count records after rejected cross-school writes: %v", err)
	}
	if forgedWriteCount != 0 {
		t.Fatalf("cross-school bulk mark created %d attendance records", forgedWriteCount)
	}
}

func TestStaffAttendanceMonthlyRetainsInactiveStaffHistoryPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school date: %v", err)
	}
	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil); err != nil {
		t.Fatalf("mark attendance before staff inactivation: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `UPDATE staff_profiles SET employment_status='inactive' WHERE principal_id=$1 AND school_id=$2`, f.staffIDs[0], f.schoolID); err != nil {
		t.Fatalf("inactivate staff profile after attendance: %v", err)
	}

	daily, err := f.repo.ListDaily(f.ctx, f.actorID, f.schoolID, day)
	if err != nil {
		t.Fatalf("list current daily attendance after inactivation: %v", err)
	}
	for _, item := range daily {
		if item.StaffPrincipalID == f.staffIDs[0] {
			t.Fatal("inactive employee remained in the current daily attendance roster")
		}
	}

	monthly, err := f.repo.ListMonthly(f.ctx, f.actorID, f.schoolID, day)
	if err != nil {
		t.Fatalf("list monthly attendance history after inactivation: %v", err)
	}
	for _, item := range monthly {
		if item.StaffPrincipalID == f.staffIDs[0] {
			if item.PresentDays != 1 {
				t.Fatalf("inactive employee monthly present days=%d want=1", item.PresentDays)
			}
			return
		}
	}
	t.Fatal("monthly attendance omitted inactive employee with retained attendance history")
}



// A School Admin's attendance permissions are bound to the actor's own school.
// Passing a different school ID to any attendance read/write path must not
// bypass that boundary, even when the staff or record ID belongs to the home school.
func TestStaffAttendanceOperationsRejectForeignSchoolScopePostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	suffix := fmt.Sprint(time.Now().UnixNano())
	var foreignSchoolID int64
	if err := f.pool.QueryRow(f.ctx, `
		INSERT INTO schools(name, code, status)
		VALUES($1, $2, 'active') RETURNING id
	`, "Attendance Isolation School "+suffix, "AI-"+suffix).Scan(&foreignSchoolID); err != nil {
		t.Fatalf("create foreign school fixture: %v", err)
	}
	if foreignSchoolID == f.schoolID {
		t.Fatal("foreign school fixture unexpectedly matches actor school")
	}

	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school-local attendance date: %v", err)
	}
	repo := f.repo
	if _, err := repo.ListDaily(f.ctx, f.actorID, foreignSchoolID, day); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("foreign-school daily read error=%v; want access denied", err)
	}
	month := time.Date(day.Year(), day.Month(), 1, 0, 0, 0, 0, time.UTC)
	if _, err := repo.ListMonthly(f.ctx, f.actorID, foreignSchoolID, month); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("foreign-school monthly read error=%v; want access denied", err)
	}
	if _, err := repo.Mark(f.ctx, f.actorID, foreignSchoolID, f.staffIDs[0], day, "present", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("foreign-school mark error=%v; want access denied", err)
	}
	if _, err := repo.MarkBulk(f.ctx, f.actorID, foreignSchoolID, f.staffIDs, day, "present", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("foreign-school bulk mark error=%v; want access denied", err)
	}

	// Create a legitimate home-school record, then try to update it while
	// supplying the foreign school ID. The update must be denied as well.
	created, err := repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil)
	if err != nil {
		t.Fatalf("create home-school attendance fixture: %v", err)
	}
	if created == nil || created.ID == nil {
		t.Fatal("home-school attendance fixture returned no record ID")
	}
	if _, err := repo.Update(f.ctx, f.actorID, foreignSchoolID, *created.ID, "late", nil); !errors.Is(err, ErrStaffAttendanceAccessDenied) {
		t.Fatalf("foreign-school update error=%v; want access denied", err)
	}

	var foreignRecords int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT COUNT(*) FROM staff_attendance_records
		WHERE school_id=$1 AND attendance_date=$2::date
	`, foreignSchoolID, schooltime.TodayDate()).Scan(&foreignRecords); err != nil {
		t.Fatalf("count foreign-school attendance records: %v", err)
	}
	if foreignRecords != 0 {
		t.Fatalf("foreign-school attendance records=%d after denied operations; want 0", foreignRecords)
	}
}

func TestStaffAttendanceWritesSerializeWithEmploymentInactivationPostgresIntegration(t *testing.T) {
    for _, mode := range []string{"single", "bulk"} {
        t.Run(mode, func(t *testing.T) {
            f := newStaffAttendanceIntegrationFixture(t)
            day, err := time.Parse("2006-01-02", schooltime.TodayDate())
            if err != nil { t.Fatalf("parse school date: %v", err) }
            targetID := f.staffIDs[0]
            inactivationTx, err := f.pool.Begin(f.ctx)
            if err != nil { t.Fatalf("begin employment inactivation: %v", err) }
            defer func() { _ = inactivationTx.Rollback(context.Background()) }()
            if _, err := inactivationTx.Exec(f.ctx, `UPDATE staff_profiles SET employment_status='inactive',updated_at=NOW() WHERE principal_id=$1 AND school_id=$2`, targetID, f.schoolID); err != nil {
                t.Fatalf("lock and inactivate attendance target: %v", err)
            }
            result := make(chan error, 1)
            started := make(chan struct{})
            go func() {
                close(started)
                if mode == "single" {
                    _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, targetID, day, "present", nil)
                    result <- err
                    return
                }
                _, err := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, day, "present", nil)
                result <- err
            }()
            <-started
            select {
            case err := <-result:
                t.Fatalf("attendance %s write completed while employment inactivation held the profile row: %v", mode, err)
            case <-time.After(150 * time.Millisecond):
            }
            if err := inactivationTx.Commit(f.ctx); err != nil { t.Fatalf("commit employment inactivation: %v", err) }
            select {
            case err := <-result:
                if !errors.Is(err, ErrStaffAttendanceNotFound) { t.Fatalf("attendance %s after inactivation error=%v; want not found", mode, err) }
            case <-time.After(5 * time.Second):
                t.Fatalf("attendance %s write did not finish after inactivation committed", mode)
            }
            var records int
            if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, f.schoolID, targetID, schooltime.TodayDate()).Scan(&records); err != nil { t.Fatalf("count attendance records after inactivation: %v", err) }
            if records != 0 { t.Fatalf("attendance records for inactive employee=%d; want 0", records) }
        })
    }
}

func TestStaffAttendanceBulkMarkRejectsMoreThanFiftyTargetsPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school date: %v", err)
	}

	// The batch-size guard runs before target lookup. The same ID is repeated
	// intentionally: this test isolates the hard 50-target API ceiling.
	staffIDs := make([]int64, 51)
	for i := range staffIDs {
		staffIDs[i] = f.staffIDs[0]
	}
	if created, err := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, staffIDs, day, "present", nil); !errors.Is(err, ErrInvalidStaffAttendance) || created != 0 {
		t.Fatalf("51-target bulk attendance created=%d error=%v; want zero and ErrInvalidStaffAttendance", created, err)
	}

	entries := make([]StaffAttendanceBulkEntry, 51)
	for i := range entries {
		entries[i] = StaffAttendanceBulkEntry{StaffPrincipalID: f.staffIDs[0], Status: "present"}
	}
	if created, err := f.repo.MarkBulkMixed(f.ctx, f.actorID, f.schoolID, entries, day); !errors.Is(err, ErrInvalidStaffAttendance) || created != 0 {
		t.Fatalf("51-entry mixed bulk attendance created=%d error=%v; want zero and ErrInvalidStaffAttendance", created, err)
	}

	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, schooltime.TodayDate()).Scan(&records); err != nil {
		t.Fatalf("count attendance records after rejected oversized batches: %v", err)
	}
	if records != 0 {
		t.Fatalf("oversized batches created %d attendance records; want zero", records)
	}
}

// Exercise the real PostgreSQL count/page queries across more than 1,000
// employees. This protects against accidental hard LIMITs and unstable page
// ordering that a mocked browser test cannot detect.
func TestStaffAttendanceDailyAndMonthlyPaginationAcrossThousandStaffPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	suffix := fmt.Sprint(time.Now().UnixNano() % 1_000_000_000)
	tag, err := f.pool.Exec(f.ctx, `
		WITH created_users AS (
			INSERT INTO users(school_id, username, password_hash, status)
			SELECT $1,
			       'att-scale-' || substr(md5(clock_timestamp()::text || g::text || txid_current()::text), 1, 16),
			       'integration-password-hash',
			       'active'
			FROM generate_series(1, 1001) AS g
			RETURNING principal_id
		)
		INSERT INTO staff_profiles(
			principal_id, school_id, employee_code, full_name, designation, mobile_number
		)
		SELECT principal_id, $1,
		       'ATT-SCALE-' || $2 || '-' || principal_id,
		       'Scale Attendance Staff ' || principal_id,
		       'Teacher', '9876543211'
		FROM created_users
	`, f.schoolID, suffix)
	if err != nil {
		t.Fatalf("create 1,001 scale-test staff profiles: %v", err)
	}
	if tag.RowsAffected() != 1001 {
		t.Fatalf("created scale-test staff profiles=%d; want 1001", tag.RowsAffected())
	}

	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil {
		t.Fatalf("parse school-local attendance date: %v", err)
	}
	// The fixture itself contributes one School Admin and two staff profiles.
	const expectedTotal = 1004
	const pageSize = 50

	dailySeen := make(map[int64]struct{}, expectedTotal)
	for offset := 0; offset < expectedTotal; offset += pageSize {
		page, total, err := f.repo.ListDailyFilteredPage(
			f.ctx, f.actorID, f.schoolID, day,
			StaffAttendanceDailyFilter{Status: "all"}, pageSize, offset,
		)
		expectedPageSize := pageSize
		if remaining := expectedTotal - offset; remaining < expectedPageSize {
			expectedPageSize = remaining
		}
		if err != nil || total != expectedTotal || len(page) != expectedPageSize {
			t.Fatalf("daily page offset=%d rows=%d total=%d err=%v; want rows=%d total=%d",
				offset, len(page), total, err, expectedPageSize, expectedTotal)
		}
		for _, item := range page {
			if _, exists := dailySeen[item.StaffPrincipalID]; exists {
				t.Fatalf("daily pagination repeated staff principal %d at offset %d", item.StaffPrincipalID, offset)
			}
			dailySeen[item.StaffPrincipalID] = struct{}{}
		}
	}
	if len(dailySeen) != expectedTotal {
		t.Fatalf("daily pagination returned %d unique staff; want %d", len(dailySeen), expectedTotal)
	}

	// Exercise the real SQL search/status predicates across the large roster.
	// Exactly one scale-test employee is marked; the remaining 1,000 must be
	// returned by the unmarked filter across all pages.
	scalePrefix := "ATT-SCALE-" + suffix + "-"
	var markedStaffID int64
	if err := f.pool.QueryRow(f.ctx, `
		SELECT principal_id FROM staff_profiles
		WHERE school_id=$1 AND employee_code LIKE $2 || '%'
		ORDER BY employee_code, principal_id LIMIT 1
	`, f.schoolID, scalePrefix).Scan(&markedStaffID); err != nil {
		t.Fatalf("select scale-test employee for status filter: %v", err)
	}
	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, markedStaffID, day, "present", nil); err != nil {
		t.Fatalf("mark one scale-test employee present: %v", err)
	}

	filter := StaffAttendanceDailyFilter{Search: "Scale Attendance Staff", Status: "unmarked"}
	filteredSeen := make(map[int64]struct{}, 1000)
	var previous *StaffAttendanceRecord
	var firstPageIDs []int64
	for offset := 0; offset < 1000; offset += pageSize {
		page, total, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, day, filter, pageSize, offset)
		expectedRows := pageSize
		if remaining := 1000 - offset; remaining < expectedRows {
			expectedRows = remaining
		}
		if err != nil || total != 1000 || len(page) != expectedRows {
			t.Fatalf("filtered daily page offset=%d rows=%d total=%d err=%v; want rows=%d total=1000",
				offset, len(page), total, err, expectedRows)
		}
		if offset == 0 {
			firstPageIDs = make([]int64, len(page))
			for i := range page { firstPageIDs[i] = page[i].StaffPrincipalID }
		}
		for _, item := range page {
			if item.Status != nil {
				t.Fatalf("unmarked filter returned staff %d with status %q", item.StaffPrincipalID, *item.Status)
			}
			if _, exists := filteredSeen[item.StaffPrincipalID]; exists {
				t.Fatalf("filtered pagination repeated staff principal %d at offset %d", item.StaffPrincipalID, offset)
			}
			if previous != nil {
				prevName, currentName := strings.ToLower(previous.FullName), strings.ToLower(item.FullName)
				outOfOrder := prevName > currentName ||
					(prevName == currentName && previous.EmployeeCode > item.EmployeeCode) ||
					(prevName == currentName && previous.EmployeeCode == item.EmployeeCode && previous.StaffPrincipalID >= item.StaffPrincipalID)
				if outOfOrder {
					t.Fatalf("filtered pagination ordering regressed between staff %d and %d", previous.StaffPrincipalID, item.StaffPrincipalID)
				}
			}
			copy := item
			previous = &copy
			filteredSeen[item.StaffPrincipalID] = struct{}{}
		}
	}
	if len(filteredSeen) != 1000 {
		t.Fatalf("search + unmarked pagination returned %d unique staff; want 1000", len(filteredSeen))
	}
	repeatedFirstPage, repeatedTotal, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, day, filter, pageSize, 0)
	if err != nil || repeatedTotal != 1000 || len(repeatedFirstPage) != len(firstPageIDs) {
		t.Fatalf("repeat filtered first page rows=%d total=%d err=%v; want %d rows and total 1000", len(repeatedFirstPage), repeatedTotal, err, len(firstPageIDs))
	}
	for i, item := range repeatedFirstPage {
		if item.StaffPrincipalID != firstPageIDs[i] {
			t.Fatalf("repeated filtered first page changed row %d from %d to %d", i, firstPageIDs[i], item.StaffPrincipalID)
		}
	}

	presentPage, presentTotal, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, day,
		StaffAttendanceDailyFilter{Search: "Scale Attendance Staff", Status: "present"}, pageSize, 0)
	if err != nil || presentTotal != 1 || len(presentPage) != 1 ||
		presentPage[0].StaffPrincipalID != markedStaffID || presentPage[0].Status == nil || *presentPage[0].Status != "present" {
		t.Fatalf("search + present filter rows=%+v total=%d err=%v; want only marked scale-test employee %d",
			presentPage, presentTotal, err, markedStaffID)
	}

	monthlySeen := make(map[int64]struct{}, expectedTotal)
	for offset := 0; offset < expectedTotal; offset += pageSize {
		page, total, err := f.repo.ListMonthlyPage(f.ctx, f.actorID, f.schoolID, day, pageSize, offset)
		expectedPageSize := pageSize
		if remaining := expectedTotal - offset; remaining < expectedPageSize {
			expectedPageSize = remaining
		}
		if err != nil || total != expectedTotal || len(page) != expectedPageSize {
			t.Fatalf("monthly page offset=%d rows=%d total=%d err=%v; want rows=%d total=%d",
				offset, len(page), total, err, expectedPageSize, expectedTotal)
		}
		for _, item := range page {
			if _, exists := monthlySeen[item.StaffPrincipalID]; exists {
				t.Fatalf("monthly pagination repeated staff principal %d at offset %d", item.StaffPrincipalID, offset)
			}
			monthlySeen[item.StaffPrincipalID] = struct{}{}
		}
	}
	if len(monthlySeen) != expectedTotal {
		t.Fatalf("monthly pagination returned %d unique staff; want %d", len(monthlySeen), expectedTotal)
	}
}

func TestStaffAttendanceMixedBulkMarkIsAtomicAndAuditedPostgresIntegration(t *testing.T){
 f:=newStaffAttendanceIntegrationFixture(t);day,err:=time.Parse("2006-01-02",schooltime.TodayDate());if err!=nil{t.Fatal(err)}
 note:="Transport delay";entries:=[]StaffAttendanceBulkEntry{{StaffPrincipalID:f.staffIDs[0],Status:"present"},{StaffPrincipalID:f.staffIDs[1],Status:"half_day",Remarks:&note}}
 created,err:=f.repo.MarkBulkMixed(f.ctx,f.actorID,f.schoolID,entries,day);if err!=nil||created!=2{t.Fatalf("created=%d err=%v",created,err)}
 var present,halfDay,audits int
 if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FILTER(WHERE status='present'),COUNT(*) FILTER(WHERE status='half_day') FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=ANY($2::bigint[]) AND attendance_date=$3::date`,f.schoolID,f.staffIDs,schooltime.TodayDate()).Scan(&present,&halfDay);err!=nil{t.Fatal(err)}
 if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.marked' AND metadata->>'bulk'='true' AND metadata->>'attendance_date'=$3`,f.schoolID,f.actorID,schooltime.TodayDate()).Scan(&audits);err!=nil{t.Fatal(err)}
 if present!=1||halfDay!=1||audits!=2{t.Fatalf("present=%d half_day=%d audits=%d",present,halfDay,audits)}
 var stored string;if err:=f.pool.QueryRow(f.ctx,`SELECT remarks FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`,f.schoolID,f.staffIDs[1],schooltime.TodayDate()).Scan(&stored);err!=nil||stored!=note{t.Fatalf("remark=%q err=%v",stored,err)}
}

func TestStaffAttendanceMixedBulkMarkSkipsAlreadyMarkedStaffPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	day, err := time.Parse("2006-01-02", schooltime.TodayDate())
	if err != nil { t.Fatalf("parse school date: %v", err) }

	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, f.staffIDs[0], day, "present", nil); err != nil {
		t.Fatalf("create existing attendance row: %v", err)
	}
	created, err := f.repo.MarkBulkMixed(f.ctx, f.actorID, f.schoolID, []StaffAttendanceBulkEntry{
		{StaffPrincipalID: f.staffIDs[0], Status: "absent"},
		{StaffPrincipalID: f.staffIDs[1], Status: "absent"},
	}, day)
	if err != nil || created != 1 {
		t.Fatalf("mixed bulk created=%d err=%v; want one new row and one skipped existing row", created, err)
	}

	var firstStatus, secondStatus string
	if err := f.pool.QueryRow(f.ctx, `SELECT status FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, f.schoolID, f.staffIDs[0], schooltime.TodayDate()).Scan(&firstStatus); err != nil {
		t.Fatalf("read pre-existing attendance: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT status FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, f.schoolID, f.staffIDs[1], schooltime.TodayDate()).Scan(&secondStatus); err != nil {
		t.Fatalf("read newly marked attendance: %v", err)
	}
	var bulkAudits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.staff_attendance.marked' AND metadata->>'bulk'='true' AND metadata->>'attendance_date'=$3`, f.schoolID, f.actorID, schooltime.TodayDate()).Scan(&bulkAudits); err != nil {
		t.Fatalf("count mixed bulk audit events: %v", err)
	}
	if firstStatus != "present" || secondStatus != "absent" || bulkAudits != 1 {
		t.Fatalf("first status=%q second status=%q bulk audits=%d; want existing present unchanged, new absent, one audit", firstStatus, secondStatus, bulkAudits)
	}
}

func TestStaffAttendanceMixedBulkMarkRollsBackWhenAuditFailsPostgresIntegration(t *testing.T) {
 f:=newStaffAttendanceIntegrationFixture(t);day,err:=time.Parse("2006-01-02",schooltime.TodayDate());if err!=nil{t.Fatal(err)}
 trigger:=fmt.Sprintf("reject_mixed_attendance_audit_%d",time.Now().UnixNano());fn:=trigger+"_fn"
 if _,err:=f.pool.Exec(f.ctx,fmt.Sprintf(`CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $body$ BEGIN IF NEW.action='school.staff_attendance.marked' THEN RAISE EXCEPTION 'forced mixed audit failure'; END IF; RETURN NEW; END; $body$;`,fn));err!=nil{t.Fatal(err)}
 if _,err:=f.pool.Exec(f.ctx,fmt.Sprintf("CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s()",trigger,fn));err!=nil{t.Fatal(err)}
 t.Cleanup(func(){_,_=f.pool.Exec(context.Background(),fmt.Sprintf("DROP TRIGGER IF EXISTS %s ON audit_events",trigger));_,_=f.pool.Exec(context.Background(),fmt.Sprintf("DROP FUNCTION IF EXISTS %s()",fn))})
 _,err=f.repo.MarkBulkMixed(f.ctx,f.actorID,f.schoolID,[]StaffAttendanceBulkEntry{{StaffPrincipalID:f.staffIDs[0],Status:"present"},{StaffPrincipalID:f.staffIDs[1],Status:"absent"}},day)
 if err==nil{t.Fatal("mixed attendance batch succeeded despite audit failure")}
 var count int
 if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=ANY($2::bigint[]) AND attendance_date=$3::date`,f.schoolID,f.staffIDs,schooltime.TodayDate()).Scan(&count);err!=nil{t.Fatal(err)}
 if count!=0{t.Fatalf("mixed batch left %d attendance records after audit failure; want 0",count)}
}

func TestStaffAttendanceRejectsDatesBeforeJoiningAndExcludesRosterPostgresIntegration(t *testing.T) {
	f := newStaffAttendanceIntegrationFixture(t)
	joiningDate := "2024-04-01"
	historicalDay := time.Date(2023, 12, 31, 0, 0, 0, 0, time.UTC)
	targetID := f.staffIDs[0]
	if _, err := f.pool.Exec(f.ctx, `UPDATE staff_profiles SET joining_date=$3::date WHERE school_id=$1 AND principal_id=$2`, f.schoolID, targetID, joiningDate); err != nil {
		t.Fatalf("set staff joining date: %v", err)
	}

	page, total, err := f.repo.ListDailyFilteredPage(f.ctx, f.actorID, f.schoolID, historicalDay, StaffAttendanceDailyFilter{Status:"all"}, 50, 0)
	if err != nil { t.Fatalf("list daily attendance before joining: %v", err) }
	if total != 2 || len(page) != 2 {
		t.Fatalf("daily roster total=%d rows=%d; employee joining 2024-04-01 must be excluded from 2023-12-31, want 2", total, len(page))
	}
	for _, item := range page {
		if item.StaffPrincipalID == targetID { t.Fatal("employee appeared in 2023 roster before 2024-04-01 joining date") }
	}

	if _, err := f.repo.Mark(f.ctx, f.actorID, f.schoolID, targetID, historicalDay, "present", nil); !errors.Is(err, ErrStaffAttendanceBeforeJoiningDate) {
		t.Fatalf("mark before joining error=%v; want ErrStaffAttendanceBeforeJoiningDate", err)
	}

	created, err := f.repo.MarkBulk(f.ctx, f.actorID, f.schoolID, f.staffIDs, historicalDay, "present", nil)
	if !errors.Is(err, ErrStaffAttendanceBeforeJoiningDate) || created != 0 {
		t.Fatalf("bulk mark before joining created=%d error=%v; want zero and ErrStaffAttendanceBeforeJoiningDate", created, err)
	}
	mixedCreated, mixedErr := f.repo.MarkBulkMixed(f.ctx, f.actorID, f.schoolID, []StaffAttendanceBulkEntry{
		{StaffPrincipalID: f.staffIDs[0], Status: "present"},
		{StaffPrincipalID: f.staffIDs[1], Status: "present"},
	}, historicalDay)
	if !errors.Is(mixedErr, ErrStaffAttendanceBeforeJoiningDate) || mixedCreated != 0 {
		t.Fatalf("mixed bulk mark before joining created=%d error=%v; want zero and ErrStaffAttendanceBeforeJoiningDate", mixedCreated, mixedErr)
	}
	var records int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND attendance_date=$2::date`, f.schoolID, historicalDay.Format("2006-01-02")).Scan(&records); err != nil {
		t.Fatalf("count records after rejected bulk: %v", err)
	}
	if records != 0 { t.Fatalf("rejected bulk created %d records; want 0", records) }
}
