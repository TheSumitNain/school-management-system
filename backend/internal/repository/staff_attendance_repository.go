package repository

import (
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "strings"
    "sort"
    "time"

    "school-management-system/internal/schooltime"

    "github.com/jackc/pgx/v5"
    "github.com/jackc/pgx/v5/pgconn"
)

// staffAttendanceToday captures one UTC instant and resolves its tenant-local
// calendar date from the authenticated operation context. The caller's
// transaction must still verify that this timezone snapshot is current before
// any domain row/advisory locks are acquired.
func staffAttendanceToday(ctx context.Context, instant time.Time) (string, error) {
    calendar, err := schooltime.CalendarFromContext(ctx)
    if err != nil {
        return "", ErrSchoolTimezoneNotConfigured
    }
    today, err := calendar.TodayDateAt(instant.UTC())
    if err != nil {
        return "", ErrSchoolTimezoneNotConfigured
    }
    return today, nil
}


var (
    ErrStaffAttendanceAccessDenied = errors.New("staff attendance access denied")
    ErrStaffAttendanceNotFound = errors.New("staff attendance record not found")
    ErrStaffAttendanceConflict = errors.New("staff attendance already exists for this employee and date")
    ErrInvalidStaffAttendance = errors.New("invalid staff attendance data")
    ErrStaffAttendanceFutureDate = errors.New("staff attendance date is in the future")
    ErrStaffAttendanceBeforeJoiningDate = errors.New("staff attendance date is before the employee joining date")
    ErrStaffAttendanceAfterEmploymentEndDate = errors.New("staff attendance date is after the employee employment end date")
    ErrStaffAttendanceRemarkTooLong = errors.New("staff attendance remark exceeds 500 characters")
    ErrStaffAttendanceLinkedLeaveRange = errors.New("attendance row belongs to a multi-day leave request")
    ErrSchoolTimezoneInvalid = errors.New("school timezone identifier is invalid")
)

type StaffAttendanceRecord struct {
    ID *int64 `json:"id"`
    SchoolID int64 `json:"school_id"`
    StaffPrincipalID int64 `json:"staff_principal_id"`
    EmployeeCode string `json:"employee_code"`
    FullName string `json:"full_name"`
    Designation string `json:"designation"`
    AttendanceDate string `json:"attendance_date"`
    Status *string `json:"status,omitempty"`
    LeaveTypeCode *string `json:"leave_type_code,omitempty"`
    LeaveDurationType *string `json:"leave_duration_type,omitempty"`
    HalfDaySession *string `json:"half_day_session,omitempty"`
    LeaveRequestID *int64 `json:"leave_request_id,omitempty"`
    Remarks *string `json:"remarks,omitempty"`
    MarkedByUsername *string `json:"marked_by_username,omitempty"`
    UpdatedAt *time.Time `json:"updated_at,omitempty"`
}

type StaffAttendanceMonthlySummary struct {
    StaffPrincipalID int64 `json:"staff_principal_id"`
    EmployeeCode string `json:"employee_code"`
    FullName string `json:"full_name"`
    Designation string `json:"designation"`
    PresentDays int `json:"present_days"`
    AbsentDays int `json:"absent_days"`
    LateDays int `json:"late_days"`
    HalfDays int `json:"half_days"`
    LeaveDays int `json:"leave_days"`
    Records json.RawMessage `json:"records"`
}

type StaffAttendanceBulkEntry struct {
 StaffPrincipalID int64 `json:"staff_principal_id"`
 Status string `json:"status"`
 Remarks *string `json:"remarks,omitempty"`
}
type StaffAttendanceRepository struct { db repositoryDB }

func NewStaffAttendanceRepository(db repositoryDB) *StaffAttendanceRepository {
    return &StaffAttendanceRepository{db: db}
}

func validStaffAttendanceStatus(status string) bool {
    switch status {
    case "present", "absent", "late", "half_day":
        return true
    default:
        return false
    }
}

func validStaffAttendanceWriteStatus(status string) bool {
    switch status {
    case "present", "absent", "half_day":
        return true
    default:
        return false
    }
}

func ensureStaffLeaveTypeForSchool(ctx context.Context, tx pgx.Tx, schoolID int64, code string) error {
    if !validStaffLeaveTypeCode(code) {
        return ErrInvalidStaffAttendance
    }
    var exists bool
    if err := tx.QueryRow(ctx, `SELECT EXISTS(
        SELECT 1
          FROM staff_leave_types school_type
          JOIN system_staff_leave_types global_type
            ON global_type.id=school_type.system_leave_type_id
         WHERE school_type.school_id=$1
           AND global_type.code=$2
           AND global_type.is_active=TRUE
    )`, schoolID, strings.TrimSpace(code)).Scan(&exists); err != nil {
        return err
    }
    if !exists {
        return ErrInvalidStaffAttendance
    }
    return nil
}

func validStaffLeaveTypeCode(code string) bool {
    switch strings.TrimSpace(code) {
    case "CL", "SL", "EL", "SCL", "CO", "ML", "PL", "CCL", "DL", "OL":
        return true
    default:
        return false
    }
}

func staffAttendanceWriteError(err error) error {
    var pgErr *pgconn.PgError
    if errors.As(err, &pgErr) {
        switch pgErr.Code {
        case "23505":
            return ErrStaffAttendanceConflict
        case "23503":
            return ErrStaffAttendanceNotFound
        case "23514":
            return ErrStaffAttendanceFutureDate
        case "22001":
            return ErrStaffAttendanceRemarkTooLong
        case "22007":
            return ErrInvalidStaffAttendance
        case "PZ001":
            return ErrSchoolTimezoneSchoolNotFound
        case "PZ002":
            return ErrSchoolTimezoneNotConfigured
        case "PZ003":
            return ErrSchoolTimezoneInvalid
        case "PZ004":
            return ErrInvalidStaffAttendance
        }
    }
    if errors.Is(err, pgx.ErrNoRows) { return ErrStaffAttendanceNotFound }
    return err
}

func (r *StaffAttendanceRepository) ListDaily(ctx context.Context, actorID, schoolID int64, day time.Time) ([]StaffAttendanceRecord, error) {
    items, _, err := r.ListDailyPage(ctx, actorID, schoolID, day, 50, 0)
    return items, err
}

type StaffAttendanceDailyFilter struct {
    Search string
    Status string
}

func (r *StaffAttendanceRepository) ListDailyPage(ctx context.Context, actorID, schoolID int64, day time.Time, limit, offset int) ([]StaffAttendanceRecord, int, error) {
    return r.ListDailyFilteredPage(ctx, actorID, schoolID, day, StaffAttendanceDailyFilter{Status: "all"}, limit, offset)
}

func (r *StaffAttendanceRepository) ListDailyFilteredPage(ctx context.Context, actorID, schoolID int64, day time.Time, filter StaffAttendanceDailyFilter, limit, offset int) ([]StaffAttendanceRecord, int, error) {
    filter.Search = strings.TrimSpace(filter.Search)
    if filter.Status == "" { filter.Status = "all" }
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || day.Year() < 1 || limit < 1 || limit > 50 || offset < 0 || offset > 1000000 ||
        len([]rune(filter.Search)) > 100 ||
        (filter.Status != "all" && filter.Status != "unmarked" && filter.Status != "leave" && !validStaffAttendanceStatus(filter.Status)) {
        return nil, 0, ErrInvalidStaffAttendance
    }
    tx, err := r.db.Begin(ctx)
    if err != nil { return nil, 0, fmt.Errorf("begin daily staff attendance snapshot: %w", err) }
    defer func() { _ = tx.Rollback(ctx) }()
    if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
        if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
            return nil, 0, fmt.Errorf("set daily staff attendance snapshot: %w", err)
        }
    }
    if err := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.read"); err != nil { return nil, 0, ErrStaffAttendanceAccessDenied }
    dayValue := day.Format("2006-01-02")
    var total int
    if err := tx.QueryRow(ctx, `
        SELECT COUNT(*)::integer
        FROM staff_profiles sp
        LEFT JOIN staff_attendance_records a
          ON a.school_id=sp.school_id AND a.staff_principal_id=sp.principal_id AND a.attendance_date=$2::date
        WHERE sp.school_id=$1 AND (sp.employment_status='active' OR sp.employment_end_date IS NOT NULL)
          AND (sp.joining_date IS NULL OR sp.joining_date <= $2::date)
          AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $2::date)
          AND ($3='' OR strpos(lower(sp.full_name),lower($3))>0
                    OR strpos(lower(sp.employee_code),lower($3))>0
                    OR strpos(lower(sp.designation),lower($3))>0)
          AND ($4='all' OR ($4='unmarked' AND a.id IS NULL) OR a.status=$4)
    `, schoolID, dayValue, filter.Search, filter.Status).Scan(&total); err != nil {
        return nil, 0, fmt.Errorf("count daily staff attendance: %w", err)
    }
    rows, err := tx.Query(ctx, `
        SELECT a.id, sp.principal_id, sp.employee_code, sp.full_name, sp.designation,
               $2::date::text, a.status, a.leave_type_code, a.leave_duration_type, request.half_day_session, a.leave_request_id, a.remarks, marker.username, a.updated_at
        FROM staff_profiles sp
        LEFT JOIN staff_attendance_records a
          ON a.school_id=sp.school_id AND a.staff_principal_id=sp.principal_id AND a.attendance_date=$2::date
        LEFT JOIN staff_leave_requests request ON request.id=a.leave_request_id AND request.school_id=a.school_id
        LEFT JOIN users marker ON marker.principal_id=a.marked_by_principal_id AND marker.school_id=a.school_id
        WHERE sp.school_id=$1 AND (sp.employment_status='active' OR sp.employment_end_date IS NOT NULL)
          AND (sp.joining_date IS NULL OR sp.joining_date <= $2::date)
          AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $2::date)
          AND ($3='' OR strpos(lower(sp.full_name),lower($3))>0
                    OR strpos(lower(sp.employee_code),lower($3))>0
                    OR strpos(lower(sp.designation),lower($3))>0)
          AND ($4='all' OR ($4='unmarked' AND a.id IS NULL) OR a.status=$4)
        ORDER BY LOWER(sp.full_name), sp.employee_code, sp.principal_id
        LIMIT $5 OFFSET $6
    `, schoolID, dayValue, filter.Search, filter.Status, limit, offset)
    if err != nil { return nil, 0, fmt.Errorf("list daily staff attendance: %w", err) }
    defer rows.Close()
    items := make([]StaffAttendanceRecord, 0)
    for rows.Next() {
        var item StaffAttendanceRecord
        if err := rows.Scan(&item.ID, &item.StaffPrincipalID, &item.EmployeeCode, &item.FullName, &item.Designation,
            &item.AttendanceDate, &item.Status, &item.LeaveTypeCode, &item.LeaveDurationType, &item.HalfDaySession, &item.LeaveRequestID, &item.Remarks, &item.MarkedByUsername, &item.UpdatedAt); err != nil {
            return nil, 0, fmt.Errorf("scan daily staff attendance: %w", err)
        }
        item.SchoolID = schoolID
        items = append(items, item)
    }
    if err := rows.Err(); err != nil { return nil, 0, fmt.Errorf("iterate daily staff attendance: %w", err) }
    rows.Close()
    if err := tx.Commit(ctx); err != nil { return nil, 0, fmt.Errorf("commit daily staff attendance snapshot: %w", err) }
    return items, total, nil
}

func (r *StaffAttendanceRepository) ListMonthly(ctx context.Context, actorID, schoolID int64, month time.Time) ([]StaffAttendanceMonthlySummary, error) {
    items, _, err := r.ListMonthlyPage(ctx, actorID, schoolID, month, 50, 0)
    return items, err
}

func (r *StaffAttendanceRepository) ListMonthlyPage(ctx context.Context, actorID, schoolID int64, month time.Time, limit, offset int) ([]StaffAttendanceMonthlySummary, int, error) {
	if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || month.Year() < 1 || limit < 1 || limit > 50 || offset < 0 || offset > 1000000 {
		return nil, 0, ErrInvalidStaffAttendance
	}
	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, 0, fmt.Errorf("begin monthly staff attendance snapshot: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, callerOwnsTransaction := r.db.(pgx.Tx); !callerOwnsTransaction {
		if _, err := tx.Exec(ctx, "SET TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY"); err != nil {
			return nil, 0, fmt.Errorf("set monthly staff attendance snapshot: %w", err)
		}
	}
	if err := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.read"); err != nil {
		return nil, 0, ErrStaffAttendanceAccessDenied
	}

	monthStart := time.Date(month.Year(), month.Month(), 1, 0, 0, 0, 0, time.UTC)
	monthEnd := monthStart.AddDate(0, 1, 0)
	from, to := monthStart.Format("2006-01-02"), monthEnd.Format("2006-01-02")
	var total int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::integer FROM staff_profiles sp
		WHERE sp.school_id=$1 AND (
            (sp.employment_status='active' AND (sp.joining_date IS NULL OR sp.joining_date < $3::date)
             AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $2::date))
            OR (sp.employment_end_date IS NOT NULL AND (sp.joining_date IS NULL OR sp.joining_date < $3::date)
                AND sp.employment_end_date >= $2::date)
            OR EXISTS (
			SELECT 1 FROM staff_attendance_records historic
			WHERE historic.school_id=sp.school_id AND historic.staff_principal_id=sp.principal_id
			  AND historic.attendance_date >= $2::date AND historic.attendance_date < $3::date
              AND (sp.joining_date IS NULL OR historic.attendance_date >= sp.joining_date)
              AND (sp.employment_end_date IS NULL OR historic.attendance_date <= sp.employment_end_date)
		))
	`, schoolID, from, to).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("count monthly staff attendance: %w", err)
	}
	rows, err := tx.Query(ctx, `
		SELECT sp.principal_id, sp.employee_code, sp.full_name, sp.designation,
		       COUNT(a.id) FILTER (WHERE a.status='present')::integer,
		       COUNT(a.id) FILTER (WHERE a.status='absent')::integer,
		       COUNT(a.id) FILTER (WHERE a.status='late')::integer,
		       COUNT(a.id) FILTER (WHERE a.status='half_day')::integer,
		       COUNT(a.id) FILTER (WHERE a.status='leave')::integer,
		       COALESCE(jsonb_agg(jsonb_build_object('id',a.id,'date',a.attendance_date,'status',a.status,'leave_type_code',a.leave_type_code,'leave_duration_type',a.leave_duration_type,'half_day_session',request.half_day_session,'leave_request_id',a.leave_request_id,'remarks',a.remarks)
		           ORDER BY a.attendance_date) FILTER (WHERE a.id IS NOT NULL), '[]'::jsonb)
		FROM staff_profiles sp
		LEFT JOIN staff_attendance_records a ON a.school_id=sp.school_id AND a.staff_principal_id=sp.principal_id
		  AND a.attendance_date >= $2::date AND a.attendance_date < $3::date
          AND (sp.joining_date IS NULL OR a.attendance_date >= sp.joining_date)
          AND (sp.employment_end_date IS NULL OR a.attendance_date <= sp.employment_end_date)
		LEFT JOIN staff_leave_requests request ON request.id=a.leave_request_id AND request.school_id=a.school_id
		WHERE sp.school_id=$1 AND (
            (sp.employment_status='active' AND (sp.joining_date IS NULL OR sp.joining_date < $3::date)
             AND (sp.employment_end_date IS NULL OR sp.employment_end_date >= $2::date))
            OR (sp.employment_end_date IS NOT NULL AND (sp.joining_date IS NULL OR sp.joining_date < $3::date)
                AND sp.employment_end_date >= $2::date)
            OR EXISTS (
			SELECT 1 FROM staff_attendance_records historic
			WHERE historic.school_id=sp.school_id AND historic.staff_principal_id=sp.principal_id
			  AND historic.attendance_date >= $2::date AND historic.attendance_date < $3::date
              AND (sp.joining_date IS NULL OR historic.attendance_date >= sp.joining_date)
              AND (sp.employment_end_date IS NULL OR historic.attendance_date <= sp.employment_end_date)
		))
		GROUP BY sp.principal_id,sp.employee_code,sp.full_name,sp.designation
		ORDER BY LOWER(sp.full_name),sp.employee_code,sp.principal_id
		LIMIT $4 OFFSET $5
	`, schoolID, from, to, limit, offset)
	if err != nil {
		return nil, 0, fmt.Errorf("list monthly staff attendance: %w", err)
	}
	items := make([]StaffAttendanceMonthlySummary, 0)
	for rows.Next() {
		var item StaffAttendanceMonthlySummary
		if err := rows.Scan(&item.StaffPrincipalID, &item.EmployeeCode, &item.FullName, &item.Designation,
			&item.PresentDays, &item.AbsentDays, &item.LateDays, &item.HalfDays, &item.LeaveDays, &item.Records); err != nil {
			rows.Close()
			return nil, 0, fmt.Errorf("scan monthly staff attendance: %w", err)
		}
		items = append(items, item)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, 0, fmt.Errorf("iterate monthly staff attendance: %w", err)
	}
	rows.Close()
	if err := tx.Commit(ctx); err != nil {
		return nil, 0, fmt.Errorf("commit monthly staff attendance snapshot: %w", err)
	}
	return items, total, nil
}

// lockActiveStaffProfiles serializes attendance writes with employment changes.
// Joining dates are inclusive: attendance before joining is rejected. Locks are
// acquired in principal-ID order so overlapping bulk batches cannot deadlock.
func lockActiveStaffProfiles(ctx context.Context, tx pgx.Tx, schoolID int64, staffIDs []int64, day time.Time) error {
    rows, err := tx.Query(ctx, `
        SELECT principal_id,
               (employment_status='active' OR employment_end_date IS NOT NULL),
               (joining_date IS NULL OR joining_date <= $3::date),
               (employment_end_date IS NULL OR employment_end_date >= $3::date)
          FROM staff_profiles
         WHERE school_id=$1 AND principal_id=ANY($2::bigint[])
         ORDER BY principal_id FOR SHARE
    `, schoolID, staffIDs, day.Format("2006-01-02"))
    if err != nil { return fmt.Errorf("lock active staff profiles for attendance: %w", err) }
    defer rows.Close()
    locked, ineligible, beforeJoining, afterEmploymentEnd := 0, false, false, false
    for rows.Next() {
        var principalID int64
        var eligible, joined, employed bool
        if err := rows.Scan(&principalID, &eligible, &joined, &employed); err != nil { return err }
        locked++
        if !eligible { ineligible = true }
        if !joined { beforeJoining = true }
        if !employed { afterEmploymentEnd = true }
    }
    if err := rows.Err(); err != nil { return err }
    if ineligible { return ErrStaffAttendanceNotFound }
    if beforeJoining { return ErrStaffAttendanceBeforeJoiningDate }
    if afterEmploymentEnd { return ErrStaffAttendanceAfterEmploymentEndDate }
    if locked != len(staffIDs) { return ErrStaffAttendanceNotFound }
    return nil
}

var ErrStaffAttendanceApprovedLeaveConflict = errors.New("attendance cannot be changed while an approved leave covers this date")

func lockStaffLeaveTimeline(ctx context.Context, tx pgx.Tx, schoolID, staffID int64) error {
    _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`, schoolID, staffID)
    if err != nil { return fmt.Errorf("lock staff leave timeline: %w", err) }
    return nil
}

func ensureNoApprovedStaffLeave(ctx context.Context, tx pgx.Tx, schoolID, staffID int64, day time.Time) error {
    var approved bool
    err := tx.QueryRow(ctx, `SELECT EXISTS (
        SELECT 1 FROM staff_leave_requests
         WHERE school_id=$1 AND staff_principal_id=$2 AND status='approved'
           AND daterange(start_date,effective_end_date,'[]') @> $3::date
    )`, schoolID, staffID, day.Format("2006-01-02")).Scan(&approved)
    if err != nil { return fmt.Errorf("check approved staff leave before attendance write: %w", err) }
    if approved { return ErrStaffAttendanceApprovedLeaveConflict }
    return nil
}

func ensureStaffAttendanceNotBeforeJoining(ctx context.Context, tx pgx.Tx, schoolID, staffID int64, day time.Time) error {
    var eligible, joined, employed bool
    err := tx.QueryRow(ctx, `
        SELECT (employment_status='active' OR employment_end_date IS NOT NULL),
               (joining_date IS NULL OR joining_date <= $3::date),
               (employment_end_date IS NULL OR employment_end_date >= $3::date)
          FROM staff_profiles
         WHERE school_id=$1 AND principal_id=$2
         FOR SHARE
    `, schoolID, staffID, day.Format("2006-01-02")).Scan(&eligible, &joined, &employed)
    if errors.Is(err, pgx.ErrNoRows) { return ErrStaffAttendanceNotFound }
    if err != nil { return fmt.Errorf("check staff employment date range: %w", err) }
    if !eligible { return ErrStaffAttendanceNotFound }
    if !joined { return ErrStaffAttendanceBeforeJoiningDate }
    if !employed { return ErrStaffAttendanceAfterEmploymentEndDate }
    return nil
}


 // lockStaffAttendanceSchoolTimezone requires the authenticated handler to
 // attach its validated tenant calendar. The school row lock is acquired before
 // staff timeline/profile/attendance/leave locks in every write transaction.
 func lockStaffAttendanceSchoolTimezone(ctx context.Context, tx pgx.Tx, schoolID int64) error {
  calendar, err := schooltime.CalendarFromContext(ctx)
  if err != nil {
   if errors.Is(err, schooltime.ErrInvalidTimeZone) { return ErrSchoolTimezoneInvalid }
   return ErrSchoolTimezoneNotConfigured
  }
  timezone, err := calendar.Timezone()
  if err != nil { return ErrSchoolTimezoneNotConfigured }
  return lockAndVerifySchoolTimezone(ctx, tx, schoolID, timezone)
 }


func staffAttendancePermissionPreflight(markErr, pastErr error) error {
    if markErr != nil && !errors.Is(markErr, ErrGuardianAccessDenied) { return markErr }
    if pastErr != nil && !errors.Is(pastErr, ErrGuardianAccessDenied) { return pastErr }
    if markErr != nil && pastErr != nil { return ErrStaffAttendanceAccessDenied }
    return nil
}

func authorizeStaffAttendanceDatePermission(markErr, pastErr error, date, today string) error {
    if markErr != nil && !errors.Is(markErr, ErrGuardianAccessDenied) {
        return markErr
    }
    if pastErr != nil && !errors.Is(pastErr, ErrGuardianAccessDenied) {
        return pastErr
    }
    requiredErr := markErr
    if date < today {
        requiredErr = pastErr
    }
    if requiredErr != nil {
        return ErrStaffAttendanceAccessDenied
    }
    return nil
}

func (r *StaffAttendanceRepository) Mark(ctx context.Context, actorID, schoolID, staffID int64, day time.Time, status string, remarks *string) (*StaffAttendanceRecord, error) {
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
        return nil, ErrInvalidStaffAttendance
    }

    date := day.Format("2006-01-02")

    tx, err := r.db.Begin(ctx)
    if err != nil { return nil, fmt.Errorf("begin staff attendance mark: %w", err) }
    defer func() { _ = tx.Rollback(ctx) }()

    markPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.mark")
    pastPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.correct_past")
    if err := staffAttendancePermissionPreflight(markPermissionErr, pastPermissionErr); err != nil { return nil, err }
    today, err := staffAttendanceToday(ctx, time.Now().UTC())
    if err != nil { return nil, err }
    if err := lockStaffAttendanceSchoolTimezone(ctx, tx, schoolID); err != nil { return nil, err }
    if err := authorizeStaffAttendanceDatePermission(markPermissionErr, pastPermissionErr, date, today); err != nil { return nil, err }
    if staffID <= 0 || day.Year() < 1 || !validStaffAttendanceWriteStatus(status) || date > today {
        return nil, ErrInvalidStaffAttendance
    }
    status = strings.TrimSpace(status)
    if remarks != nil {
        value := strings.TrimSpace(*remarks)
        if len([]rune(value)) > 500 { return nil, ErrStaffAttendanceRemarkTooLong }
        if value == "" { remarks = nil } else { remarks = &value }
    }

    if err := lockStaffLeaveTimeline(ctx, tx, schoolID, staffID); err != nil { return nil, err }
    if err := ensureNoApprovedStaffLeave(ctx, tx, schoolID, staffID, day); err != nil { return nil, err }
    if err := lockActiveStaffProfiles(ctx, tx, schoolID, []int64{staffID}, day); err != nil {
        return nil, err
    }

    var id int64
    err = tx.QueryRow(ctx, `
        INSERT INTO staff_attendance_records
            (school_id, staff_principal_id, attendance_date, status, remarks, marked_by_principal_id, updated_by_principal_id)
        VALUES ($1,$2,$3,$4,$5,$6,$6)
        RETURNING id
    `, schoolID, staffID, date, status, remarks, actorID).Scan(&id)
    if err != nil { return nil, staffAttendanceWriteError(err) }

    if _, err := tx.Exec(ctx, `
        INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
        VALUES($1,$2,'school.staff_attendance.marked','staff_attendance_record',$3,'success',
               jsonb_build_object('staff_principal_id',$4::bigint,'attendance_date',$5::date,'status',$6::text))
    `, actorID, schoolID, fmt.Sprint(id), staffID, date, status); err != nil {
        return nil, fmt.Errorf("audit staff attendance mark: %w", err)
    }
    if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit staff attendance mark: %w", err) }
    return r.get(ctx, schoolID, id)
}

func (r *StaffAttendanceRepository) MarkLeave(ctx context.Context, actorID, schoolID, staffID int64, day time.Time, leaveCode, duration string, halfDaySession *string, remarks *string) (*StaffAttendanceRecord, error) {
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || staffID <= 0 || !validStaffLeaveTypeCode(leaveCode) || (duration != "full_day" && duration != "half_day") { return nil, ErrInvalidStaffAttendance }

    if duration == "half_day" { if halfDaySession == nil || (*halfDaySession != "first_half" && *halfDaySession != "second_half") { return nil, ErrInvalidStaffAttendance } } else { halfDaySession = nil }
    date := day.Format("2006-01-02");
    if day.Year() < 1 { return nil, ErrInvalidStaffAttendance }
    if remarks != nil { value := strings.TrimSpace(*remarks); if len([]rune(value)) > 500 { return nil, ErrStaffAttendanceRemarkTooLong }; if value == "" { remarks = nil } else { remarks = &value } }
    tx, err := r.db.Begin(ctx); if err != nil { return nil, fmt.Errorf("begin manual staff leave attendance: %w", err) }
    defer func() { _ = tx.Rollback(ctx) }()
    markPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.mark")
    pastPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.correct_past")
    if err := staffAttendancePermissionPreflight(markPermissionErr, pastPermissionErr); err != nil { return nil, err }
    today, err := staffAttendanceToday(ctx, time.Now().UTC())
    if err != nil { return nil, err }
    if err := lockStaffAttendanceSchoolTimezone(ctx, tx, schoolID); err != nil { return nil, err }
    if err := lockSchoolScheduleWrite(ctx, tx, schoolID); err != nil { return nil, err }
    if err := authorizeStaffAttendanceDatePermission(markPermissionErr, pastPermissionErr, date, today); err != nil { return nil, err }
    if date > today { return nil, ErrStaffAttendanceFutureDate }
    if err := ensureStaffLeaveTypeForSchool(ctx, tx, schoolID, leaveCode); err != nil { return nil, err }
    // Take the leave-timeline lock before the profile row lock, matching
    // employment-date updates and leave request creation to avoid lock inversion.
    if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`, schoolID, staffID); err != nil { return nil, fmt.Errorf("lock staff leave timeline: %w", err) }
    if err := lockActiveStaffProfiles(ctx, tx, schoolID, []int64{staffID}, day); err != nil { return nil, err }
    var overlap bool
    if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND status IN ('pending','approved') AND daterange(start_date,effective_end_date,'[]') && daterange($3::date,$3::date,'[]'))`, schoolID, staffID, date).Scan(&overlap); err != nil { return nil, fmt.Errorf("check existing staff leave requests: %w", err) }
    if overlap { return nil, ErrStaffAttendanceConflict }
    var leaveTypeID, systemLeaveTypeID int64
    if err := tx.QueryRow(ctx, `SELECT school_type.id,global_type.id FROM staff_leave_types school_type JOIN system_staff_leave_types global_type ON global_type.id=school_type.system_leave_type_id WHERE school_type.school_id=$1 AND global_type.code=$2 AND global_type.is_active=TRUE`, schoolID, leaveCode).Scan(&leaveTypeID, &systemLeaveTypeID); err != nil { return nil, staffAttendanceWriteError(err) }
    reason := "Manually entered in Daily Attendance"; if remarks != nil { reason = *remarks }
    var leaveRequestID int64
    if err := tx.QueryRow(ctx, `INSERT INTO staff_leave_requests (school_id,staff_principal_id,leave_type_id,system_leave_type_id,start_date,end_date,duration_type,half_day_session,reason,status,decided_by_principal_id,decided_at,created_by_principal_id) VALUES ($1,$2,$3,$4,$5::date,$5::date,$6,$7,$8,'approved',$9,NOW(),$9) RETURNING id`, schoolID,staffID,leaveTypeID,systemLeaveTypeID,date,duration,halfDaySession,reason,actorID).Scan(&leaveRequestID); err != nil { return nil, staffAttendanceWriteError(err) }
    var id int64
    err = tx.QueryRow(ctx, `INSERT INTO staff_attendance_records (school_id,staff_principal_id,attendance_date,status,leave_type_code,leave_duration_type,leave_request_id,remarks,marked_by_principal_id,updated_by_principal_id) VALUES ($1,$2,$3,'leave',$4,$5,$6,$7,$8,$8) RETURNING id`, schoolID,staffID,date,leaveCode,duration,leaveRequestID,remarks,actorID).Scan(&id)
    if err != nil { return nil, staffAttendanceWriteError(err) }
    if _, err := tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,'staff.leave.manually_recorded','staff_leave_request',$3,'success',jsonb_build_object('staff_principal_id',$4::bigint,'attendance_date',$5::date,'leave_type_code',$6::text,'duration_type',$7::text,'half_day_session',$8::text,'source','daily_attendance'))`, actorID,schoolID,fmt.Sprint(leaveRequestID),staffID,date,leaveCode,duration,halfDaySession); err != nil { return nil, fmt.Errorf("audit manual staff leave request: %w", err) }
    if _, err := tx.Exec(ctx, `INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,'school.staff_attendance.leave_marked','staff_attendance_record',$3,'success',jsonb_build_object('staff_principal_id',$4::bigint,'attendance_date',$5::date,'status','leave','leave_type_code',$6::text,'leave_duration_type',$7::text,'leave_request_id',$8::bigint))`, actorID,schoolID,fmt.Sprint(id),staffID,date,leaveCode,duration,leaveRequestID); err != nil { return nil, fmt.Errorf("audit manual staff leave attendance: %w", err) }
    if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit manual staff leave attendance: %w", err) }
    return r.get(ctx,schoolID,id)
}
func (r *StaffAttendanceRepository) UpdateLeave(ctx context.Context, actorID, schoolID, recordID int64, leaveCode, duration string, halfDaySession *string, remarks *string) (*StaffAttendanceRecord, error) {
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || recordID <= 0 ||
        !validStaffLeaveTypeCode(leaveCode) || (duration != "full_day" && duration != "half_day") { return nil, ErrInvalidStaffAttendance }

    if duration == "half_day" { if halfDaySession == nil || (*halfDaySession != "first_half" && *halfDaySession != "second_half") { return nil, ErrInvalidStaffAttendance } } else { halfDaySession = nil }
    if remarks != nil { value:=strings.TrimSpace(*remarks); if len([]rune(value))>500{return nil,ErrStaffAttendanceRemarkTooLong};if value==""{remarks=nil}else{remarks=&value} }
    tx,err:=r.db.Begin(ctx);if err!=nil{return nil,fmt.Errorf("begin staff leave attendance correction: %w",err)}
    defer func(){_=tx.Rollback(ctx)}()
    sameDayErr:=authorizeGuardian(ctx,tx,actorID,schoolID,"staff.attendance.update_same_day")
    pastErr:=authorizeGuardian(ctx,tx,actorID,schoolID,"staff.attendance.correct_past")
    if sameDayErr!=nil&&!errors.Is(sameDayErr,ErrGuardianAccessDenied){return nil,sameDayErr}
    if pastErr!=nil&&!errors.Is(pastErr,ErrGuardianAccessDenied){return nil,pastErr}
    canSame,canPast:=sameDayErr==nil,pastErr==nil
    if !canSame&&!canPast{return nil,ErrStaffAttendanceAccessDenied}
    today, err := staffAttendanceToday(ctx, time.Now().UTC())
    if err != nil { return nil, err }
    if err:=lockStaffAttendanceSchoolTimezone(ctx,tx,schoolID);err!=nil{return nil,err}
    if err:=lockSchoolScheduleWrite(ctx,tx,schoolID);err!=nil{return nil,err}
    if err:=ensureStaffLeaveTypeForSchool(ctx,tx,schoolID,leaveCode);err!=nil{return nil,err}
    var observedDay time.Time
    var observedStaffID,observedLeaveRequestID int64
    if err:=tx.QueryRow(ctx,`SELECT staff_principal_id,attendance_date,COALESCE(leave_request_id,0) FROM staff_attendance_records WHERE id=$1 AND school_id=$2`,recordID,schoolID).Scan(&observedStaffID,&observedDay,&observedLeaveRequestID);err!=nil{
        if errors.Is(err,pgx.ErrNoRows)&&canSame&&canPast{return nil,ErrStaffAttendanceNotFound}
        if errors.Is(err,pgx.ErrNoRows){return nil,ErrStaffAttendanceAccessDenied};return nil,err
    }
    observedDayText:=observedDay.Format("2006-01-02")
    if observedDayText<today&&!canPast{return nil,ErrStaffAttendanceAccessDenied}
    if observedDayText>=today&&!canSame{return nil,ErrStaffAttendanceAccessDenied}
    if _,err:=tx.Exec(ctx,`SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`,schoolID,observedStaffID);err!=nil{return nil,fmt.Errorf("lock staff leave timeline for correction: %w",err)}

    // Lock the attendance row only after the timeline lock, matching leave
    // approval's order. Recheck its identity fields in case it changed while
    // this transaction waited for the timeline lock.
    var day time.Time
    var staffID,leaveRequestID int64
    if err:=tx.QueryRow(ctx,`SELECT staff_principal_id,attendance_date,COALESCE(leave_request_id,0) FROM staff_attendance_records WHERE id=$1 AND school_id=$2 FOR UPDATE`,recordID,schoolID).Scan(&staffID,&day,&leaveRequestID);err!=nil{
        if errors.Is(err,pgx.ErrNoRows){return nil,ErrStaffAttendanceNotFound};return nil,err
    }
    if staffID!=observedStaffID || !day.Equal(observedDay) || leaveRequestID!=observedLeaveRequestID {
        return nil,ErrStaffAttendanceConflict
    }
    dayText:=day.Format("2006-01-02")
    if dayText<today&&!canPast{return nil,ErrStaffAttendanceAccessDenied}
    if dayText>=today&&!canSame{return nil,ErrStaffAttendanceAccessDenied}
    if err:=ensureStaffAttendanceNotBeforeJoining(ctx,tx,schoolID,staffID,day);err!=nil{return nil,err}
    var leaveTypeID,systemLeaveTypeID int64
    if err:=tx.QueryRow(ctx,`SELECT school_type.id,global_type.id FROM staff_leave_types school_type JOIN system_staff_leave_types global_type ON global_type.id=school_type.system_leave_type_id WHERE school_type.school_id=$1 AND global_type.code=$2 AND global_type.is_active=TRUE`,schoolID,leaveCode).Scan(&leaveTypeID,&systemLeaveTypeID);err!=nil{return nil,staffAttendanceWriteError(err)}
    createdCanonicalRequest := false
    if leaveRequestID!=0 {
        var requestStart,requestEnd time.Time
        var requestStatus string
        if err:=tx.QueryRow(ctx,`SELECT start_date,end_date,status FROM staff_leave_requests WHERE id=$1 AND school_id=$2 AND staff_principal_id=$3 FOR UPDATE`,leaveRequestID,schoolID,staffID).Scan(&requestStart,&requestEnd,&requestStatus);err!=nil{return nil,staffAttendanceWriteError(err)}
        if requestStatus!="approved"||requestStart.Format("2006-01-02")!=dayText||requestEnd.Format("2006-01-02")!=dayText{return nil,ErrStaffAttendanceLinkedLeaveRange}
        tag,err:=tx.Exec(ctx,`UPDATE staff_leave_requests SET leave_type_id=$3,system_leave_type_id=$4,duration_type=$5,half_day_session=$6,reason=COALESCE($7,reason),updated_at=NOW() WHERE id=$1 AND school_id=$2 AND status='approved'`,leaveRequestID,schoolID,leaveTypeID,systemLeaveTypeID,duration,halfDaySession,remarks)
        if err!=nil{return nil,leaveWriteError(err)};if tag.RowsAffected()!=1{return nil,ErrStaffAttendanceNotFound}
    } else {
        var overlap bool
        if err:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND status IN ('pending','approved') AND daterange(start_date,end_date,'[]') && daterange($3::date,$3::date,'[]'))`,schoolID,staffID,dayText).Scan(&overlap);err!=nil{return nil,err}
        if overlap{return nil,ErrStaffAttendanceConflict}
        reason:="Manually entered in Daily Attendance";if remarks!=nil{reason=*remarks}
        if err:=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests(school_id,staff_principal_id,leave_type_id,system_leave_type_id,start_date,end_date,duration_type,half_day_session,reason,status,decided_by_principal_id,decided_at,created_by_principal_id) VALUES($1,$2,$3,$4,$5::date,$5::date,$6,$7,$8,'approved',$9,NOW(),$9) RETURNING id`,schoolID,staffID,leaveTypeID,systemLeaveTypeID,dayText,duration,halfDaySession,reason,actorID).Scan(&leaveRequestID);err!=nil{return nil,staffAttendanceWriteError(err)}
        createdCanonicalRequest = true
    }
    if _,err:=tx.Exec(ctx,`UPDATE staff_attendance_records SET status='leave',leave_type_code=$3,leave_duration_type=$4,leave_request_id=$5,remarks=$6,updated_by_principal_id=$7,updated_at=NOW() WHERE id=$1 AND school_id=$2`,recordID,schoolID,leaveCode,duration,leaveRequestID,remarks,actorID);err!=nil{return nil,staffAttendanceWriteError(err)}
    action:="staff.leave.attendance_corrected";if createdCanonicalRequest { action="staff.leave.manually_recorded" }
    if _,err:=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,$3,'staff_leave_request',$4,'success',jsonb_build_object('staff_principal_id',$5::bigint,'attendance_date',$6::date,'leave_type_code',$7::text,'duration_type',$8::text,'half_day_session',$9::text,'source','daily_attendance_correction'))`,actorID,schoolID,action,fmt.Sprint(leaveRequestID),staffID,dayText,leaveCode,duration,halfDaySession);err!=nil{return nil,fmt.Errorf("audit corrected canonical staff leave: %w",err)}
    if _,err:=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,'school.staff_attendance.leave_updated','staff_attendance_record',$3,'success',jsonb_build_object('staff_principal_id',$4::bigint,'attendance_date',$5::date,'status','leave','leave_type_code',$6::text,'leave_duration_type',$7::text,'leave_request_id',$8::bigint))`,actorID,schoolID,fmt.Sprint(recordID),staffID,dayText,leaveCode,duration,leaveRequestID);err!=nil{return nil,fmt.Errorf("audit staff leave attendance correction: %w",err)}
    if err:=tx.Commit(ctx);err!=nil{return nil,fmt.Errorf("commit staff leave attendance correction: %w",err)}
    return r.get(ctx,schoolID,recordID)
}
func (r *StaffAttendanceRepository) Update(ctx context.Context, actorID, schoolID, recordID int64, status string, remarks *string) (*StaffAttendanceRecord, error) {
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
        return nil, ErrInvalidStaffAttendance
    }

    tx, err := r.db.Begin(ctx)
    if err != nil { return nil, fmt.Errorf("begin staff attendance update: %w", err) }
    defer func() { _ = tx.Rollback(ctx) }()

    // Determine the actor's attendance-write scope before looking up the
    // record. A caller with neither permission must not be able to enumerate
    // attendance record IDs through different not-found/forbidden responses.
    sameDayErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.update_same_day")
    pastErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.correct_past")
    if sameDayErr != nil && !errors.Is(sameDayErr, ErrGuardianAccessDenied) {
        return nil, fmt.Errorf("authorize same-day staff attendance update: %w", sameDayErr)
    }
    if pastErr != nil && !errors.Is(pastErr, ErrGuardianAccessDenied) {
        return nil, fmt.Errorf("authorize past staff attendance correction: %w", pastErr)
    }
    canUpdateSameDay := sameDayErr == nil
    canCorrectPast := pastErr == nil
    if !canUpdateSameDay && !canCorrectPast {
        return nil, ErrStaffAttendanceAccessDenied
    }
    today, err := staffAttendanceToday(ctx, time.Now().UTC())
    if err != nil { return nil, err }
    if err := lockStaffAttendanceSchoolTimezone(ctx, tx, schoolID); err != nil { return nil, err }
    if recordID <= 0 || !validStaffAttendanceWriteStatus(strings.TrimSpace(status)) {
        return nil, ErrInvalidStaffAttendance
    }
    status = strings.TrimSpace(status)
    if remarks != nil {
        value := strings.TrimSpace(*remarks)
        if len([]rune(value)) > 500 { return nil, ErrStaffAttendanceRemarkTooLong }
        if value == "" { remarks = nil } else { remarks = &value }
    }

    var observedDay time.Time
    var observedStaffID, observedLeaveRequestID int64
    err = tx.QueryRow(ctx, `
        SELECT staff_principal_id, attendance_date, COALESCE(leave_request_id,0)
          FROM staff_attendance_records
         WHERE id = $1 AND school_id = $2
    `, recordID, schoolID).Scan(&observedStaffID, &observedDay, &observedLeaveRequestID)
    if errors.Is(err, pgx.ErrNoRows) {
        if canUpdateSameDay && canCorrectPast { return nil, ErrStaffAttendanceNotFound }
        return nil, ErrStaffAttendanceAccessDenied
    }
    if err != nil { return nil, fmt.Errorf("read staff attendance identity: %w", err) }

    if _, err := tx.Exec(ctx, `
        SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))
    `, schoolID, observedStaffID); err != nil {
        return nil, fmt.Errorf("lock staff leave timeline for attendance update: %w", err)
    }

    // The timeline lock is acquired before the attendance row lock, matching
    // linked leave corrections and employment-date updates. Recheck identity
    // after waiting so a stale record cannot be updated under the wrong lock.
    var day time.Time
    var staffID, leaveRequestID int64
    err = tx.QueryRow(ctx, `
        SELECT staff_principal_id, attendance_date, COALESCE(leave_request_id,0)
          FROM staff_attendance_records
         WHERE id = $1 AND school_id = $2
         FOR UPDATE
    `, recordID, schoolID).Scan(&staffID, &day, &leaveRequestID)
    if errors.Is(err, pgx.ErrNoRows) { return nil, ErrStaffAttendanceNotFound }
    if err != nil { return nil, fmt.Errorf("lock staff attendance record: %w", err) }
    if staffID != observedStaffID || !day.Equal(observedDay) || leaveRequestID != observedLeaveRequestID {
        return nil, ErrStaffAttendanceConflict
    }

    if day.Format("2006-01-02") < today {
        if !canCorrectPast { return nil, ErrStaffAttendanceAccessDenied }
    } else if !canUpdateSameDay {
        return nil, ErrStaffAttendanceAccessDenied
    }
    if err := ensureStaffAttendanceNotBeforeJoining(ctx, tx, schoolID, staffID, day); err != nil { return nil, err }
    // Approved leave is canonical and immutable from Attendance, including past-date corrections.
    if leaveRequestID != 0 { return nil, ErrStaffAttendanceApprovedLeaveConflict }
    if err := ensureNoApprovedStaffLeave(ctx, tx, schoolID, staffID, day); err != nil { return nil, err }

    _, err = tx.Exec(ctx, `
        UPDATE staff_attendance_records
           SET status = $3, leave_type_code = NULL, leave_duration_type = NULL, leave_request_id = NULL, remarks = $4, updated_by_principal_id = $5, updated_at = NOW()
         WHERE id = $1 AND school_id = $2
    `, recordID, schoolID, status, remarks, actorID)
    if err != nil { return nil, staffAttendanceWriteError(err) }
    if _, err := tx.Exec(ctx, `
        INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
        VALUES($1,$2,'school.staff_attendance.updated','staff_attendance_record',$3,'success',
               jsonb_build_object('staff_principal_id',$4::bigint,'attendance_date',$5::date,'status',$6::text))
    `, actorID, schoolID, fmt.Sprint(recordID), staffID, day.Format("2006-01-02"), status); err != nil {
        return nil, fmt.Errorf("audit staff attendance update: %w", err)
    }
    if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit staff attendance update: %w", err) }
    return r.get(ctx, schoolID, recordID)
}

func (r *StaffAttendanceRepository) get(ctx context.Context, schoolID, recordID int64) (*StaffAttendanceRecord, error) {
    var item StaffAttendanceRecord
    err := r.db.QueryRow(ctx, `
        SELECT a.id, a.school_id, a.staff_principal_id, sp.employee_code, sp.full_name, sp.designation,
               a.attendance_date::text, a.status, a.leave_type_code, a.leave_duration_type, request.half_day_session, a.leave_request_id, a.remarks, marker.username, a.updated_at
        FROM staff_attendance_records a
        JOIN staff_profiles sp ON sp.principal_id = a.staff_principal_id AND sp.school_id = a.school_id
        LEFT JOIN staff_leave_requests request ON request.id=a.leave_request_id AND request.school_id=a.school_id
        JOIN users marker ON marker.principal_id = a.marked_by_principal_id AND marker.school_id = a.school_id
        WHERE a.school_id = $1 AND a.id = $2
    `, schoolID, recordID).Scan(&item.ID, &item.SchoolID, &item.StaffPrincipalID, &item.EmployeeCode, &item.FullName,
        &item.Designation, &item.AttendanceDate, &item.Status, &item.LeaveTypeCode, &item.LeaveDurationType, &item.HalfDaySession, &item.LeaveRequestID, &item.Remarks, &item.MarkedByUsername, &item.UpdatedAt)
    if err != nil { return nil, staffAttendanceWriteError(err) }
    return &item, nil
}

func (r *StaffAttendanceRepository) MarkBulkMixed(ctx context.Context, actorID, schoolID int64, entries []StaffAttendanceBulkEntry, day time.Time) (int, error) {
 if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 || len(entries)==0 || len(entries)>50 || day.Year()<1 { return 0, ErrInvalidStaffAttendance }

 date:=day.Format("2006-01-02")
 tx,err:=r.db.Begin(ctx); if err!=nil{return 0,fmt.Errorf("begin mixed bulk staff attendance mark: %w",err)}
 defer func(){_=tx.Rollback(ctx)}()
 markPermissionErr:=authorizeGuardian(ctx,tx,actorID,schoolID,"staff.attendance.mark")
 pastPermissionErr:=authorizeGuardian(ctx,tx,actorID,schoolID,"staff.attendance.correct_past")
 if err:=staffAttendancePermissionPreflight(markPermissionErr,pastPermissionErr);err!=nil{return 0,err}
 today,err:=staffAttendanceToday(ctx,time.Now().UTC());if err!=nil{return 0,err}
 if err:=lockStaffAttendanceSchoolTimezone(ctx,tx,schoolID);err!=nil{return 0,err}
 if err:=authorizeStaffAttendanceDatePermission(markPermissionErr,pastPermissionErr,date,today);err!=nil{return 0,err}
 ids:=make([]int64,0,len(entries)); seen:=make(map[int64]struct{},len(entries))
 for i:=range entries { e:=&entries[i]; e.Status=strings.TrimSpace(e.Status); if e.StaffPrincipalID<=0||!validStaffAttendanceWriteStatus(e.Status){return 0,ErrInvalidStaffAttendance}; if _,ok:=seen[e.StaffPrincipalID];ok{return 0,ErrInvalidStaffAttendance};seen[e.StaffPrincipalID]=struct{}{};ids=append(ids,e.StaffPrincipalID);if e.Remarks!=nil{v:=strings.TrimSpace(*e.Remarks);if len([]rune(v))>500{return 0,ErrInvalidStaffAttendance};if v==""{e.Remarks=nil}else{e.Remarks=&v}} }
 if date>today{return 0,ErrStaffAttendanceFutureDate}
 sortedIDs:=append([]int64(nil),ids...)
 sort.Slice(sortedIDs,func(i,j int)bool{return sortedIDs[i]<sortedIDs[j]})
 for _,staffID:=range sortedIDs { if err:=lockStaffLeaveTimeline(ctx,tx,schoolID,staffID);err!=nil{return 0,err} }
 for _,staffID:=range ids { if err:=ensureNoApprovedStaffLeave(ctx,tx,schoolID,staffID,day);err!=nil{return 0,err} }
 if err:=lockActiveStaffProfiles(ctx,tx,schoolID,ids,day);err!=nil{return 0,err}
 payload,err:=json.Marshal(entries);if err!=nil{return 0,fmt.Errorf("encode mixed staff attendance batch: %w",err)}
 var created int
 err=tx.QueryRow(ctx,`
 WITH requested AS (
  SELECT staff_principal_id,status,remarks FROM jsonb_to_recordset($2::jsonb) AS item(staff_principal_id bigint,status text,remarks text)
 ), inserted AS (
  INSERT INTO staff_attendance_records(school_id,staff_principal_id,attendance_date,status,remarks,marked_by_principal_id,updated_by_principal_id)
  SELECT $1,requested.staff_principal_id,$3::date,requested.status,requested.remarks,$4,$4 FROM requested
  ON CONFLICT (school_id,staff_principal_id,attendance_date) DO NOTHING
  RETURNING id,staff_principal_id,status
 ), audited AS (
  INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  SELECT $4,$1,'school.staff_attendance.marked','staff_attendance_record',inserted.id::text,'success',
   jsonb_build_object('staff_principal_id',inserted.staff_principal_id,'attendance_date',$3::date,'status',inserted.status,'bulk',TRUE)
  FROM inserted RETURNING 1
 ) SELECT COUNT(*)::integer FROM audited
 `,schoolID,payload,date,actorID).Scan(&created)
 if err!=nil{return 0,staffAttendanceWriteError(fmt.Errorf("insert and audit mixed bulk staff attendance: %w",err))}
 if err:=tx.Commit(ctx);err!=nil{return 0,fmt.Errorf("commit mixed bulk staff attendance: %w",err)}
 return created,nil
}

func (r *StaffAttendanceRepository) MarkBulk(ctx context.Context, actorID, schoolID int64, staffIDs []int64, day time.Time, status string, remarks *string) (int, error) {
    if r == nil || r.db == nil || actorID <= 0 || schoolID <= 0 {
        return 0, ErrInvalidStaffAttendance
    }

    date := day.Format("2006-01-02")

    tx, err := r.db.Begin(ctx)
    if err != nil { return 0, fmt.Errorf("begin bulk staff attendance mark: %w", err) }
    defer func() { _ = tx.Rollback(ctx) }()

    markPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.mark")
    pastPermissionErr := authorizeGuardian(ctx, tx, actorID, schoolID, "staff.attendance.correct_past")
    if err := staffAttendancePermissionPreflight(markPermissionErr, pastPermissionErr); err != nil { return 0, err }
    today, err := staffAttendanceToday(ctx, time.Now().UTC())
    if err != nil { return 0, err }
    if err := lockStaffAttendanceSchoolTimezone(ctx, tx, schoolID); err != nil { return 0, err }
    if err := authorizeStaffAttendanceDatePermission(markPermissionErr, pastPermissionErr, date, today); err != nil { return 0, err }
    if date > today { return 0, ErrStaffAttendanceFutureDate }
    if len(staffIDs) == 0 || len(staffIDs) > 50 || day.Year() < 1 || !validStaffAttendanceWriteStatus(status) {
        return 0, ErrInvalidStaffAttendance
    }
    seen := make(map[int64]struct{}, len(staffIDs))
    for _, staffID := range staffIDs {
        if staffID <= 0 { return 0, ErrInvalidStaffAttendance }
        if _, exists := seen[staffID]; exists { return 0, ErrInvalidStaffAttendance }
        seen[staffID] = struct{}{}
    }
    status = strings.TrimSpace(status)
    if remarks != nil {
        value := strings.TrimSpace(*remarks)
        if len([]rune(value)) > 500 { return 0, ErrStaffAttendanceRemarkTooLong }
        if value == "" { remarks = nil } else { remarks = &value }
    }

    sortedIDs := append([]int64(nil), staffIDs...)
    sort.Slice(sortedIDs, func(i, j int) bool { return sortedIDs[i] < sortedIDs[j] })
    for _, staffID := range sortedIDs {
        if err := lockStaffLeaveTimeline(ctx, tx, schoolID, staffID); err != nil { return 0, err }
    }
    for _, staffID := range staffIDs {
        if err := ensureNoApprovedStaffLeave(ctx, tx, schoolID, staffID, day); err != nil { return 0, err }
    }

    if err := lockActiveStaffProfiles(ctx, tx, schoolID, staffIDs, day); err != nil {
        return 0, err
    }

    // Insert the whole batch and its audit trail in one database round trip.
    // The data-modifying CTE keeps every attendance row atomic with its audit event.
    var created int
    err = tx.QueryRow(ctx, `
        WITH inserted AS (
            INSERT INTO staff_attendance_records
                (school_id, staff_principal_id, attendance_date, status, remarks, marked_by_principal_id, updated_by_principal_id)
            SELECT $1, target.staff_principal_id, $3::date, $4, $5, $6, $6
              FROM unnest($2::bigint[]) AS target(staff_principal_id)
            ON CONFLICT (school_id, staff_principal_id, attendance_date) DO NOTHING
            RETURNING id, staff_principal_id
        ), audited AS (
            INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
            SELECT $6,$1,'school.staff_attendance.marked','staff_attendance_record',inserted.id::text,'success',
                   jsonb_build_object('staff_principal_id',inserted.staff_principal_id,'attendance_date',$3::date,'status',$4::text,'bulk',TRUE)
              FROM inserted
            RETURNING 1
        )
        SELECT COUNT(*)::integer FROM audited
    `, schoolID, staffIDs, date, status, remarks, actorID).Scan(&created)
    if err != nil { return 0, staffAttendanceWriteError(fmt.Errorf("insert and audit bulk staff attendance: %w", err)) }
    if err := tx.Commit(ctx); err != nil { return 0, fmt.Errorf("commit bulk staff attendance mark: %w", err) }
    return created, nil
}
