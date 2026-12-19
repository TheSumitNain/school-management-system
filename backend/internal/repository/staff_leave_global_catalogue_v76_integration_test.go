package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

    "school-management-system/internal/schooltime"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestGlobalStaffLeaveCatalogueAndCanonicalAttendanceLinkPostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	t.Cleanup(cancel)

	var adminPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, userID).Scan(&adminPrincipalID, &schoolID); err != nil {
		t.Fatalf("load integration School Admin identity: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure canonical leave fixture timezone: %v", err)
	}
	calendar, err := schooltime.NewCalendar("Asia/Kolkata")
	if err != nil { t.Fatalf("create canonical leave fixture calendar: %v", err) }
	ctx, err = schooltime.WithCalendar(ctx, calendar)
	if err != nil { t.Fatalf("attach canonical leave fixture calendar: %v", err) }
	platformAdminID := ensurePlatformAdminLifecycleActor(t, pool)
	var roleID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND principal_type='staff' AND scope_type='school' AND is_system=TRUE`, schoolID).Scan(&roleID); err != nil {
		t.Fatalf("load School Admin role: %v", err)
	}
	var legacyCatalogueGrants int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)
		FROM public.role_permissions rp
		JOIN public.roles r ON r.id=rp.role_id
		JOIN public.permissions p ON p.id=rp.permission_id
		WHERE p.permission_key='staff.leave.manage_types'
		  AND r.principal_type='staff' AND r.scope_type='school'
	`).Scan(&legacyCatalogueGrants); err != nil {
		t.Fatalf("count legacy school leave catalogue mutation grants: %v", err)
	}
	if legacyCatalogueGrants != 0 {
		t.Fatalf("legacy school leave catalogue mutation grants=%d want=0", legacyCatalogueGrants)
	}
	var protectionTriggerState string
	if err := pool.QueryRow(ctx, `
		SELECT tgenabled
		FROM pg_trigger
		WHERE tgrelid='public.role_permissions'::regclass
		  AND tgname='trg_protect_system_role_permissions'
		  AND NOT tgisinternal
	`).Scan(&protectionTriggerState); err != nil {
		t.Fatalf("load system-role permission protection trigger state: %v", err)
	}
	if protectionTriggerState != "O" {
		t.Fatalf("system-role permission protection trigger state=%q want enabled (O)", protectionTriggerState)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`, adminPrincipalID, roleID, platformAdminID); err != nil {
		t.Fatalf("grant School Admin role to test principal: %v", err)
	}
	suffix := fmt.Sprint(time.Now().UnixNano())
	var staffPrincipalID int64
	if err := pool.QueryRow(ctx, `
		INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-password-hash','active')
		RETURNING principal_id
	`, schoolID, "v76stf-"+suffix[len(suffix)-8:]).Scan(&staffPrincipalID); err != nil {
		t.Fatalf("create leave applicant user: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status)
		VALUES($1,$2,$3,'V76 Leave Applicant','Teacher',$4,'active')
	`, staffPrincipalID, schoolID, "V76-"+suffix, "9876"+suffix[len(suffix)-6:]); err != nil {
		t.Fatalf("create leave applicant profile: %v", err)
	}

	var catalogueCount int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM system_staff_leave_types`).Scan(&catalogueCount); err != nil {
		t.Fatalf("count global staff leave catalogue: %v", err)
	}
	if catalogueCount != 10 {
		t.Fatalf("global catalogue count=%d want=10", catalogueCount)
	}

	var schoolTypeCount, mappedTypeCount int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE system_leave_type_id IS NOT NULL)
		FROM staff_leave_types WHERE school_id=$1
	`, schoolID).Scan(&schoolTypeCount, &mappedTypeCount); err != nil {
		t.Fatalf("count school leave types and global mappings: %v", err)
	}
	if schoolTypeCount < 10 || mappedTypeCount != 10 {
		t.Fatalf("school catalogue rows=%d mapped=%d; want at least 10 rows and exactly 10 canonical mappings", schoolTypeCount, mappedTypeCount)
	}

	var clID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM system_staff_leave_types WHERE code='CL'`).Scan(&clID); err != nil {
		t.Fatalf("load permanent CL catalogue ID: %v", err)
	}
	var mappedCL int64
	if err := pool.QueryRow(ctx, `
		SELECT system_leave_type_id FROM staff_leave_types
		WHERE school_id=$1 AND system_code='CL'
	`, schoolID).Scan(&mappedCL); err != nil {
		t.Fatalf("load school CL mapping: %v", err)
	}
	if mappedCL != clID {
		t.Fatalf("school CL global ID=%d want stable catalogue ID=%d", mappedCL, clID)
	}

	if _, err := pool.Exec(ctx, `UPDATE system_staff_leave_types SET name='School Custom Rename' WHERE code='CL'`); err == nil {
		t.Fatal("direct mutation of system-owned leave catalogue unexpectedly succeeded")
	}

	var canonicalTypeID int64
	if err := pool.QueryRow(ctx, `
		SELECT id FROM staff_leave_types WHERE school_id=$1 AND system_code='CL'
	`, schoolID).Scan(&canonicalTypeID); err != nil {
		t.Fatalf("load school CL compatibility ID: %v", err)
	}
	// Leave requests cannot be backdated; use the next eligible school date for this projection test.
	day := time.Now().AddDate(0, 0, 1).Format("2006-01-02")
	leaveRepo := NewStaffLeaveRepository(pool)
	request, err := leaveRepo.CreateRequest(ctx, adminPrincipalID, schoolID, StaffLeaveRequest{
		StaffPrincipalID: staffPrincipalID,
		LeaveTypeID: canonicalTypeID,
		StartDate: day,
		EndDate: day,
		DurationType: "full_day",
		Reason: "Canonical attendance link integration",
	})
	if err != nil {
		t.Fatalf("create canonical CL leave request: %v", err)
	}
	var requestGlobalTypeID int64
	if err := pool.QueryRow(ctx, `SELECT system_leave_type_id FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, request.ID, schoolID).Scan(&requestGlobalTypeID); err != nil {
		t.Fatalf("load canonical request global leave type ID: %v", err)
	}
	if requestGlobalTypeID != clID {
		t.Fatalf("request global leave type ID=%d want permanent CL ID=%d", requestGlobalTypeID, clID)
	}
	if err := leaveRepo.Decide(ctx, adminPrincipalID, schoolID, request.ID, true, nil); err != nil {
		t.Fatalf("approve canonical CL leave request and project attendance: %v", err)
	}

	var projectedStatus, projectedCode, projectedDuration string
	var projectedRequestID int64
	if err := pool.QueryRow(ctx, `
		SELECT status,leave_type_code,leave_duration_type,leave_request_id
		FROM staff_attendance_records
		WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date
	`, schoolID, staffPrincipalID, day).Scan(&projectedStatus,&projectedCode,&projectedDuration,&projectedRequestID); err != nil {
		t.Fatalf("load automatically projected attendance row: %v", err)
	}
	if projectedStatus!="leave" || projectedCode!="CL" || projectedDuration!="full_day" || projectedRequestID!=request.ID {
		t.Fatalf("automatic attendance projection=(%s,%s,%s,%d), want (leave,CL,full_day,%d)",projectedStatus,projectedCode,projectedDuration,projectedRequestID,request.ID)
	}

	// A direct Daily Attendance leave entry must create the same canonical
	// approved request used by the Leave workspace, including half-day session.
	manualDay := time.Now().AddDate(0, 0, -3)
	session := "second_half"
	attendanceRepo := NewStaffAttendanceRepository(pool)
	manualRecord, err := attendanceRepo.MarkLeave(ctx, adminPrincipalID, schoolID, staffPrincipalID, manualDay, "SL", "half_day", &session, nil)
	if err != nil {
		t.Fatalf("create canonical manual half-day leave from Attendance: %v", err)
	}
	if manualRecord.Status == nil || *manualRecord.Status != "leave" ||
		manualRecord.LeaveTypeCode == nil || *manualRecord.LeaveTypeCode != "SL" ||
		manualRecord.LeaveDurationType == nil || *manualRecord.LeaveDurationType != "half_day" ||
		manualRecord.HalfDaySession == nil || *manualRecord.HalfDaySession != "second_half" ||
		manualRecord.LeaveRequestID == nil {
		t.Fatalf("manual leave attendance metadata=%+v; want linked SL half-day second_half", manualRecord)
	}
	var manualRequestStatus, manualDuration string
	var manualSession *string
	var manualRequestTypeID int64
	if err := pool.QueryRow(ctx, `
		SELECT status,duration_type,half_day_session,system_leave_type_id
		FROM staff_leave_requests WHERE id=$1 AND school_id=$2 AND staff_principal_id=$3
	`, *manualRecord.LeaveRequestID, schoolID, staffPrincipalID).Scan(&manualRequestStatus, &manualDuration, &manualSession, &manualRequestTypeID); err != nil {
		t.Fatalf("load canonical manual leave request: %v", err)
	}
	if manualRequestStatus != "approved" || manualDuration != "half_day" || manualSession == nil ||
		*manualSession != "second_half" || manualRequestTypeID == 0 {
		t.Fatalf("canonical manual leave=(%s,%s,%v,%d), want approved/half_day/second_half/global type", manualRequestStatus, manualDuration, manualSession, manualRequestTypeID)
	}
	// A correction audit failure must restore the canonical request and
	// linked Attendance projection to their previous values.
	correctionAuditSuffix := suffix[len(suffix)-8:]
	correctionAuditTrigger := "test_reject_leave_correction_audit_" + correctionAuditSuffix
	correctionAuditFunction := "test_reject_leave_correction_audit_fn_" + correctionAuditSuffix
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $leave_correction_audit$
		BEGIN
			IF NEW.action = 'staff.leave.attendance_corrected' THEN
				RAISE EXCEPTION 'forced leave correction audit failure';
			END IF;
			RETURN NEW;
		END;
		$leave_correction_audit$
	`, correctionAuditFunction)); err != nil {
		t.Fatalf("create leave correction audit failure function: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s()`, correctionAuditTrigger, correctionAuditFunction)); err != nil {
		t.Fatalf("install leave correction audit failure trigger: %v", err)
	}
	failedCorrectionSession := "first_half"
	if _, err := attendanceRepo.UpdateLeave(ctx, adminPrincipalID, schoolID, *manualRecord.ID, "EL", "half_day", &failedCorrectionSession, nil); err == nil {
		t.Fatal("linked leave correction must fail when its audit insert fails")
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf("DROP TRIGGER %s ON audit_events", correctionAuditTrigger)); err != nil {
		t.Fatalf("remove leave correction audit failure trigger: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf("DROP FUNCTION %s()", correctionAuditFunction)); err != nil {
		t.Fatalf("remove leave correction audit failure function: %v", err)
	}
	var preservedCode, preservedDuration string
	var preservedSession *string
	if err := pool.QueryRow(ctx, `
		SELECT global_type.code,request.duration_type,request.half_day_session
		FROM staff_leave_requests request
		JOIN system_staff_leave_types global_type ON global_type.id=request.system_leave_type_id
		WHERE request.id=$1 AND request.school_id=$2
	`, *manualRecord.LeaveRequestID, schoolID).Scan(&preservedCode, &preservedDuration, &preservedSession); err != nil {
		t.Fatalf("reload canonical leave after failed correction: %v", err)
	}
	var preservedAttendanceCode string
	if err := pool.QueryRow(ctx, `SELECT leave_type_code FROM staff_attendance_records WHERE id=$1 AND school_id=$2`, *manualRecord.ID, schoolID).Scan(&preservedAttendanceCode); err != nil {
		t.Fatalf("reload attendance after failed correction: %v", err)
	}
	if preservedCode != "SL" || preservedDuration != "half_day" || preservedSession == nil || *preservedSession != "second_half" || preservedAttendanceCode != "SL" {
		t.Fatalf("failed correction changed source/projection: request=(%s,%s,%v), attendance=%s", preservedCode, preservedDuration, preservedSession, preservedAttendanceCode)
	}

	correctedSession := "first_half"
	corrected, err := attendanceRepo.UpdateLeave(ctx, adminPrincipalID, schoolID, *manualRecord.ID, "EL", "half_day", &correctedSession, nil)
	if err != nil {
		t.Fatalf("correct linked manual leave: %v", err)
	}
	if corrected.LeaveTypeCode == nil || *corrected.LeaveTypeCode != "EL" ||
		corrected.HalfDaySession == nil || *corrected.HalfDaySession != "first_half" ||
		corrected.LeaveRequestID == nil || *corrected.LeaveRequestID != *manualRecord.LeaveRequestID {
		t.Fatalf("corrected attendance metadata=%+v; want same canonical request with EL first_half", corrected)
	}
	if _, err := attendanceRepo.Update(ctx, adminPrincipalID, schoolID, *manualRecord.ID, "present", nil); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) {
		t.Fatalf("convert approved linked leave to Present error=%v want ErrStaffAttendanceApprovedLeaveConflict", err)
	}
	var canonicalStatus string
	if err := pool.QueryRow(ctx, `SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, *manualRecord.LeaveRequestID, schoolID).Scan(&canonicalStatus); err != nil {
		t.Fatalf("load canonical request status after rejected attendance correction: %v", err)
	}
	if canonicalStatus != "approved" {
		t.Fatalf("canonical request status=%q after rejected attendance correction; want approved", canonicalStatus)
	}
	var preservedAttendanceStatus string
	var preservedAttendanceLink *int64
	if err := pool.QueryRow(ctx, `SELECT status,leave_request_id FROM staff_attendance_records WHERE id=$1 AND school_id=$2`, *manualRecord.ID, schoolID).Scan(&preservedAttendanceStatus, &preservedAttendanceLink); err != nil {
		t.Fatalf("load attendance row after rejected correction: %v", err)
	}
	if preservedAttendanceStatus != "leave" || preservedAttendanceLink == nil || *preservedAttendanceLink != *manualRecord.LeaveRequestID {
		t.Fatalf("attendance after rejected correction=(%s,%v), want (leave,%d)", preservedAttendanceStatus, preservedAttendanceLink, *manualRecord.LeaveRequestID)
	}
	if _, err := attendanceRepo.MarkLeave(ctx, adminPrincipalID, schoolID, staffPrincipalID, manualDay, "SL", "half_day", &session, nil); !errors.Is(err, ErrStaffAttendanceConflict) {
		t.Fatalf("duplicate manual leave while canonical request remains approved error=%v want ErrStaffAttendanceConflict", err)
	}

	// An audit failure must roll back both the canonical manual request and
	// its daily Attendance projection.
	auditSuffix := suffix[len(suffix)-8:]
	auditTrigger := "test_reject_manual_leave_audit_" + auditSuffix
	auditFunction := "test_reject_manual_leave_audit_fn_" + auditSuffix
	if _, err := pool.Exec(ctx, fmt.Sprintf(`
		CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $manual_leave_audit$
		BEGIN
			IF NEW.action = 'staff.leave.manually_recorded' THEN
				RAISE EXCEPTION 'forced manual leave audit failure';
			END IF;
			RETURN NEW;
		END;
		$manual_leave_audit$
	`, auditFunction)); err != nil {
		t.Fatalf("create manual leave audit failure function: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf(`CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s()`, auditTrigger, auditFunction)); err != nil {
		t.Fatalf("install manual leave audit failure trigger: %v", err)
	}
	auditFailureDay := time.Now().AddDate(0, 0, -4)
	if _, err := attendanceRepo.MarkLeave(ctx, adminPrincipalID, schoolID, staffPrincipalID, auditFailureDay, "CL", "full_day", nil, nil); err == nil {
		t.Fatal("manual leave must fail when its required audit insert fails")
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf("DROP TRIGGER %s ON audit_events", auditTrigger)); err != nil {
		t.Fatalf("remove manual leave audit failure trigger: %v", err)
	}
	if _, err := pool.Exec(ctx, fmt.Sprintf("DROP FUNCTION %s()", auditFunction)); err != nil {
		t.Fatalf("remove manual leave audit failure function: %v", err)
	}
	var rolledBackManualRequests, rolledBackManualAttendance int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND start_date=$3::date AND end_date=$3::date`, schoolID, staffPrincipalID, auditFailureDay.Format("2006-01-02")).Scan(&rolledBackManualRequests); err != nil {
		t.Fatalf("count manual requests after forced audit failure: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, schoolID, staffPrincipalID, auditFailureDay.Format("2006-01-02")).Scan(&rolledBackManualAttendance); err != nil {
		t.Fatalf("count attendance after forced audit failure: %v", err)
	}
	if rolledBackManualRequests != 0 || rolledBackManualAttendance != 0 {
		t.Fatalf("manual leave audit failure left partial rows: requests=%d attendance=%d", rolledBackManualRequests, rolledBackManualAttendance)
	}

	// A single-date correction must not partially rewrite a multi-day approved
	// request; the full canonical request remains the unit of correction.
	multiStart := time.Now().AddDate(0, 0, 8).Format("2006-01-02")
	multiEnd := time.Now().AddDate(0, 0, 9).Format("2006-01-02")
	multiRequest, err := leaveRepo.CreateRequest(ctx, adminPrincipalID, schoolID, StaffLeaveRequest{
		StaffPrincipalID: staffPrincipalID, LeaveTypeID: canonicalTypeID,
		StartDate: multiStart, EndDate: multiEnd, DurationType: "full_day",
		Reason: "Multi-day correction guard integration",
	})
	if err != nil {
		t.Fatalf("create multi-day leave request: %v", err)
	}
	if err := leaveRepo.Decide(ctx, adminPrincipalID, schoolID, multiRequest.ID, true, nil); err != nil {
		t.Fatalf("approve multi-day leave request: %v", err)
	}
	var multiAttendanceID int64
	if err := pool.QueryRow(ctx, `SELECT id FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date`, schoolID, staffPrincipalID, multiStart).Scan(&multiAttendanceID); err != nil {
		t.Fatalf("load first multi-day attendance projection: %v", err)
	}
	if _, err := attendanceRepo.UpdateLeave(ctx, adminPrincipalID, schoolID, multiAttendanceID, "SL", "full_day", nil, nil); !errors.Is(err, ErrStaffAttendanceLinkedLeaveRange) {
		t.Fatalf("partial multi-day leave edit error=%v want ErrStaffAttendanceLinkedLeaveRange", err)
	}
	if _, err := attendanceRepo.Update(ctx, adminPrincipalID, schoolID, multiAttendanceID, "present", nil); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) {
		t.Fatalf("approved multi-day leave attendance edit error=%v want ErrStaffAttendanceApprovedLeaveConflict", err)
	}
	var multiStatus string
	var multiAttendanceCount int
	if err := pool.QueryRow(ctx, `SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, multiRequest.ID, schoolID).Scan(&multiStatus); err != nil {
		t.Fatalf("reload multi-day request after rejected correction: %v", err)
	}
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM staff_attendance_records WHERE leave_request_id=$1`, multiRequest.ID).Scan(&multiAttendanceCount); err != nil {
		t.Fatalf("count multi-day projections after rejected correction: %v", err)
	}
	if multiStatus != "approved" || multiAttendanceCount != 2 {
		t.Fatalf("multi-day request/projections after rejected correction=(%s,%d), want approved/2", multiStatus, multiAttendanceCount)
	}

	_, err = pool.Exec(ctx, `
		INSERT INTO staff_attendance_records
			(school_id,staff_principal_id,attendance_date,status,leave_type_code,
			 leave_duration_type,leave_request_id,marked_by_principal_id,updated_by_principal_id)
		VALUES ($1,$2,$3::date,'leave','SL','full_day',$4,$5,$5)
	`, schoolID, staffPrincipalID, time.Now().AddDate(0, 0, -2).Format("2006-01-02"), request.ID, adminPrincipalID)
	if err == nil {
		t.Fatal("attendance projection with mismatched leave type unexpectedly succeeded")
	}

	var linkedCount int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM staff_attendance_records WHERE leave_request_id=$1
	`, request.ID).Scan(&linkedCount); err != nil {
		t.Fatalf("count canonical attendance links: %v", err)
	}
	if linkedCount != 1 {
		t.Fatalf("canonical leave attendance links=%d want=1", linkedCount)
	}

	// A linked attendance projection cannot outlive or be detached from its canonical request.
	if _, err := pool.Exec(ctx, `DELETE FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, request.ID, schoolID); err == nil {
		t.Fatal("deleting a leave request referenced by attendance unexpectedly succeeded")
	} else {
		var pgErr *pgconn.PgError
		if !errors.As(err, &pgErr) || pgErr.Code != "23001" {
			t.Fatalf("delete referenced canonical leave request error=%v; want FK violation", err)
		}
	}
}
