package repository

import (
 "context"
 "errors"
 "fmt"
 "strings"
 "time"

 "school-management-system/internal/schooltime"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgconn"
)


// staffLeaveCalendarSnapshot captures one instant and the authenticated
// tenant calendar before the transaction begins. The caller must verify this
// exact timezone under the school-row FOR SHARE lock before domain locks.
func staffLeaveCalendarSnapshot(ctx context.Context, instant time.Time) (string, string, error) {
    calendar, err := schooltime.CalendarFromContext(ctx)
    if err != nil {
        return "", "", ErrSchoolTimezoneNotConfigured
    }
    timezone, err := calendar.Timezone()
    if err != nil {
        return "", "", ErrSchoolTimezoneNotConfigured
    }
    today, err := calendar.TodayDateAt(instant.UTC())
    if err != nil {
        return "", "", ErrSchoolTimezoneNotConfigured
    }
    return today, timezone, nil
}

var (
 ErrStaffLeaveAccessDenied = errors.New("staff leave access denied")
 ErrStaffLeaveNotFound = errors.New("staff leave record not found")
 ErrStaffLeaveConflict = errors.New("staff leave request conflicts with another request")
 ErrStaffLeaveCancellationNotAllowed = errors.New("past approved leave dates cannot be cancelled")
 ErrInvalidStaffLeave = errors.New("invalid staff leave data")
)

type StaffLeaveType struct {
 ID int64 `json:"id"`
 SystemLeaveTypeID int64 `json:"system_leave_type_id"`
 Code string `json:"code"`
 Name string `json:"name"`
 // IsPaid is retained for legacy API compatibility only. Payroll owns pay treatment.
 IsPaid bool `json:"is_paid"`
 RequiresApproval bool `json:"requires_approval"`
 IsActive bool `json:"is_active"`
}
type StaffLeaveRequest struct {
 ID int64 `json:"id"`
 StaffPrincipalID int64 `json:"staff_principal_id"`
 EmployeeCode string `json:"employee_code,omitempty"`
 StaffName string `json:"staff_name,omitempty"`
 LeaveTypeID int64 `json:"leave_type_id"`
 LeaveTypeName string `json:"leave_type_name,omitempty"`
 StartDate string `json:"start_date"`
 EndDate string `json:"end_date"`
 DurationType string `json:"duration_type"`
 HalfDaySession *string `json:"half_day_session,omitempty"`
 Reason string `json:"reason"`
 Status string `json:"status"`
 DecisionComment *string `json:"decision_comment,omitempty"`
 DecidedByUsername *string `json:"decided_by_username,omitempty"`
 DecidedAt *time.Time `json:"decided_at,omitempty"`
 CreatedAt time.Time `json:"created_at"`
	EffectiveEndDate string `json:"effective_end_date"`
	CancelledStartDate *string `json:"cancelled_start_date,omitempty"`
	CancelledEndDate *string `json:"cancelled_end_date,omitempty"`
	CancellationReason *string `json:"cancellation_reason,omitempty"`
	CancelledByUsername *string `json:"cancelled_by_username,omitempty"`
	CancelledAt *time.Time `json:"cancelled_at,omitempty"`
}
type HolidayAcademicYear struct {
 ID int64 `json:"id"`
 Name string `json:"name"`
 StartsOn string `json:"starts_on"`
 EndsOn string `json:"ends_on"`
 Status string `json:"status"`
 IsCurrent bool `json:"is_current"`
}
type SchoolHoliday struct {
 ID int64 `json:"id"`
 AcademicYearID int64 `json:"academic_year_id,omitempty"`
 HolidayDate string `json:"holiday_date"`
 StartDate string `json:"start_date"`
 EndDate string `json:"end_date"`
 Name string `json:"name"`
 Category string `json:"category"`
 Description *string `json:"description,omitempty"`
 IsActive bool `json:"is_active"`
}
func validSchoolHolidayCategory(category string) bool {
 switch category {
 case "national_public", "state_regional", "religious_festival", "vacation_break", "school_closure_special", "other":
  return true
 default:
  return false
 }
}

type StaffLeaveRepository struct{ db repositoryDB }
func NewStaffLeaveRepository(db repositoryDB)*StaffLeaveRepository{return &StaffLeaveRepository{db:db}}

func leaveWriteError(err error)error{
 var p *pgconn.PgError
 if errors.As(err,&p){switch p.Code{
 case "23505","23P01":return fmt.Errorf("%w: %s",ErrStaffLeaveConflict,p.Message)
 case "23503","23514","22001","22007":return fmt.Errorf("%w: %s",ErrInvalidStaffLeave,p.Message)
 }}
 if errors.Is(err,pgx.ErrNoRows){return ErrStaffLeaveNotFound}
 return err
}
func validateStaffLeaveNotBackdated(start, today time.Time) error {
 if start.Before(today) { return ErrInvalidStaffLeave }
 return nil
}

func cleanOptional(v *string,max int)(*string,error){
 if v==nil{return nil,nil}; s:=strings.TrimSpace(*v);if s==""{return nil,nil};if len([]rune(s))>max{return nil,ErrInvalidStaffLeave};return &s,nil
}
func(r *StaffLeaveRepository) ListHolidayAcademicYears(ctx context.Context, actor, school int64) ([]HolidayAcademicYear, error) {
 if r == nil || r.db == nil || actor <= 0 || school <= 0 { return nil, ErrInvalidStaffLeave }
 if err := authorizeGuardian(ctx, r.db, actor, school, "staff.holidays.read"); err != nil {
  if !errors.Is(err, ErrGuardianAccessDenied) { return nil, err }
  if manageErr := authorizeGuardian(ctx, r.db, actor, school, "staff.holidays.manage"); manageErr != nil {
   if leaveErr := authorizeGuardian(ctx, r.db, actor, school, "staff.leave.read"); leaveErr != nil { return nil, ErrStaffLeaveAccessDenied }
  }
 }
 rows, err := r.db.Query(ctx, `SELECT id, name, starts_on::text, ends_on::text, status, is_current
 FROM academic_years WHERE school_id=$1 ORDER BY starts_on DESC, id DESC`, school)
 if err != nil { return nil, fmt.Errorf("list holiday academic years: %w", err) }
 defer rows.Close()
 items := make([]HolidayAcademicYear, 0)
 for rows.Next() {
  var item HolidayAcademicYear
  if err := rows.Scan(&item.ID, &item.Name, &item.StartsOn, &item.EndsOn, &item.Status, &item.IsCurrent); err != nil { return nil, fmt.Errorf("scan holiday academic year: %w", err) }
  items = append(items, item)
 }
 if err := rows.Err(); err != nil { return nil, fmt.Errorf("iterate holiday academic years: %w", err) }
 return items, nil
}

func(r *StaffLeaveRepository) ListTypes(ctx context.Context,actor,school int64)([]StaffLeaveType,error){
 if r==nil||r.db==nil{return nil,ErrInvalidStaffLeave}
 if err := authorizeGuardian(ctx,r.db,actor,school,"staff.leave.read"); err != nil {
  if !errors.Is(err, ErrGuardianAccessDenied) {
   return nil, err
  }
  if attendanceErr := authorizeGuardian(ctx,r.db,actor,school,"staff.attendance.read"); attendanceErr != nil {
   return nil, ErrStaffLeaveAccessDenied
  }
 }
 rows,e:=r.db.Query(ctx,`SELECT school_type.id,global_type.id,global_type.code,global_type.name,
 FALSE,TRUE,global_type.is_active
 FROM system_staff_leave_types global_type
 JOIN staff_leave_types school_type
   ON school_type.system_leave_type_id=global_type.id AND school_type.school_id=$1
 ORDER BY CASE global_type.code WHEN 'CL' THEN 1 WHEN 'SL' THEN 2 WHEN 'EL' THEN 3
   WHEN 'SCL' THEN 4 WHEN 'CO' THEN 5 WHEN 'ML' THEN 6 WHEN 'PL' THEN 7
   WHEN 'CCL' THEN 8 WHEN 'DL' THEN 9 WHEN 'OL' THEN 10 END,global_type.id`,school);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StaffLeaveType{};for rows.Next(){var x StaffLeaveType;if e=rows.Scan(&x.ID,&x.SystemLeaveTypeID,&x.Code,&x.Name,&x.IsPaid,&x.RequiresApproval,&x.IsActive);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(r *StaffLeaveRepository) SaveType(ctx context.Context,actor,school,id int64,x StaffLeaveType)(*StaffLeaveType,error){
 // School-scoped catalogue writes are permanently disabled. Catalogue lifecycle is
 // managed centrally and is deliberately not exposed through school permissions.
 if r==nil||r.db==nil{return nil,ErrInvalidStaffLeave}
 return nil,ErrStaffLeaveAccessDenied
}
func parseStaffLeaveDate(value string) (time.Time,error) {
 parsed,err:=time.Parse("2006-01-02",value)
 if err!=nil || parsed.Year()<1 || parsed.Format("2006-01-02")!=value { return time.Time{},ErrInvalidStaffLeave }
 return parsed,nil
}

func validateStaffLeaveRequestDateFilters(onDate,fromDate,toDate string) error {
 parseOptional:=func(value string)(time.Time,error){
  if value=="" { return time.Time{},nil }
  return parseStaffLeaveDate(value)
 }
 if (fromDate=="") != (toDate=="") { return ErrInvalidStaffLeave }
 if _,err:=parseOptional(onDate);err!=nil{return err}
 from,err:=parseOptional(fromDate);if err!=nil{return err}
 to,err:=parseOptional(toDate);if err!=nil{return err}
 if fromDate!="" && to.Before(from) { return ErrInvalidStaffLeave }
 return nil
}

func(r *StaffLeaveRepository) ListRequests(ctx context.Context,actor,school int64,status string,staffID int64,onDate,fromDate,toDate string)([]StaffLeaveRequest,error){
 if r==nil||r.db==nil{return nil,ErrInvalidStaffLeave}
 if authorizeGuardian(ctx,r.db,actor,school,"staff.leave.read")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if err:=validateStaffLeaveRequestDateFilters(onDate,fromDate,toDate);err!=nil{return nil,err}
 rows,e:=r.db.Query(ctx,`SELECT q.id,q.staff_principal_id,sp.employee_code,sp.full_name,q.leave_type_id,
  COALESCE(global_type.name,t.name),q.start_date::text,q.end_date::text,q.duration_type,q.half_day_session,q.reason,
  CASE WHEN q.status='approved' AND q.cancelled_start_date IS NOT NULL THEN 'partially_cancelled' ELSE q.status END,
  q.decision_comment,u.username,q.decided_at,q.created_at,q.effective_end_date::text,
  q.cancelled_start_date::text,q.cancelled_end_date::text,q.cancellation_reason,cu.username,q.cancelled_at
  FROM staff_leave_requests q
  JOIN staff_profiles sp ON sp.principal_id=q.staff_principal_id AND sp.school_id=q.school_id
  JOIN staff_leave_types t ON t.id=q.leave_type_id AND t.school_id=q.school_id
  LEFT JOIN system_staff_leave_types global_type ON global_type.id=q.system_leave_type_id
  LEFT JOIN users u ON u.principal_id=q.decided_by_principal_id AND u.school_id=q.school_id
  LEFT JOIN users cu ON cu.principal_id=q.cancelled_by_principal_id AND cu.school_id=q.school_id
  WHERE q.school_id=$1
    AND ($2='' OR q.status=$2 OR ($2='partially_cancelled' AND q.status='approved' AND q.cancelled_start_date IS NOT NULL))
    AND ($3=0 OR q.staff_principal_id=$3)
    AND (NULLIF($4,'') IS NULL OR daterange(q.start_date,CASE WHEN q.status='approved' AND q.cancelled_start_date IS NOT NULL THEN q.effective_end_date ELSE q.end_date END,'[]') @> NULLIF($4,'')::date)
    AND (NULLIF($5,'') IS NULL OR daterange(q.start_date,CASE WHEN q.status='approved' AND q.cancelled_start_date IS NOT NULL THEN q.effective_end_date ELSE q.end_date END,'[]') && daterange(NULLIF($5,'')::date,NULLIF($6,'')::date,'[]'))
  ORDER BY q.created_at DESC,q.id DESC`,school,status,staffID,onDate,fromDate,toDate)
 if e!=nil{return nil,e};defer rows.Close()
 out:=[]StaffLeaveRequest{}
 for rows.Next(){
  var x StaffLeaveRequest
  if e=rows.Scan(&x.ID,&x.StaffPrincipalID,&x.EmployeeCode,&x.StaffName,&x.LeaveTypeID,&x.LeaveTypeName,
   &x.StartDate,&x.EndDate,&x.DurationType,&x.HalfDaySession,&x.Reason,&x.Status,&x.DecisionComment,
   &x.DecidedByUsername,&x.DecidedAt,&x.CreatedAt,&x.EffectiveEndDate,&x.CancelledStartDate,
   &x.CancelledEndDate,&x.CancellationReason,&x.CancelledByUsername,&x.CancelledAt);e!=nil{return nil,e}
  out=append(out,x)
 }
 return out,rows.Err()
}
func(r *StaffLeaveRepository) CreateRequest(ctx context.Context,actor,school int64,x StaffLeaveRequest)(*StaffLeaveRequest,error){
 if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.manage_requests")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if x.StaffPrincipalID<=0||x.LeaveTypeID<=0{return nil,ErrInvalidStaffLeave}
 start,e:=parseStaffLeaveDate(x.StartDate);if e!=nil{return nil,ErrInvalidStaffLeave};end,e:=parseStaffLeaveDate(x.EndDate);if e!=nil||end.Before(start){return nil,ErrInvalidStaffLeave}
 today,timezone,e:=staffLeaveCalendarSnapshot(ctx,time.Now().UTC());if e!=nil{return nil,e}
 if e=lockAndVerifySchoolTimezone(ctx,tx,school,timezone);e!=nil{return nil,e}
 if e=lockSchoolScheduleWrite(ctx,tx,school);e!=nil{return nil,e}
 todayDate,e:=parseStaffLeaveDate(today);if e!=nil{return nil,ErrInvalidStaffLeave};if e=validateStaffLeaveNotBackdated(start,todayDate);e!=nil{return nil,e}
 x.DurationType=strings.TrimSpace(x.DurationType);x.Reason=strings.TrimSpace(x.Reason)
 if len([]rune(x.Reason))==0||len([]rune(x.Reason))>1000{return nil,ErrInvalidStaffLeave}
 if x.DurationType=="half_day"{if !start.Equal(end)||x.HalfDaySession==nil||(*x.HalfDaySession!="first_half"&&*x.HalfDaySession!="second_half"){return nil,ErrInvalidStaffLeave}}else if x.DurationType=="full_day"{x.HalfDaySession=nil}else{return nil,ErrInvalidStaffLeave}
 // Serialize overlap checks per school/staff so simultaneous submissions cannot both pass.
 if _,e=tx.Exec(ctx,`SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`,school,x.StaffPrincipalID);e!=nil{return nil,e}
 // Hold a shared row lock until the request and its audit event commit. A concurrent
 // employment inactivation must wait, or complete first and make this check fail.
 var activeProfileID int64
 e=tx.QueryRow(ctx,`SELECT principal_id FROM staff_profiles WHERE principal_id=$1 AND school_id=$2
       AND (employment_status='active' OR employment_end_date IS NOT NULL) FOR SHARE`,x.StaffPrincipalID,school).Scan(&activeProfileID)
 if errors.Is(e,pgx.ErrNoRows){return nil,ErrStaffLeaveNotFound};if e!=nil{return nil,e}
 if e=ensureStaffAttendanceNotBeforeJoining(ctx,tx,school,x.StaffPrincipalID,start);e!=nil{return nil,e}
 if e=ensureStaffAttendanceNotBeforeJoining(ctx,tx,school,x.StaffPrincipalID,end);e!=nil{return nil,e}
 var leaveTypeCode string
 var systemLeaveTypeID int64
 e=tx.QueryRow(ctx,`SELECT global_type.code,global_type.id
 FROM staff_leave_types school_type
 JOIN system_staff_leave_types global_type ON global_type.id=school_type.system_leave_type_id
 WHERE school_type.id=$1 AND school_type.school_id=$2 AND global_type.is_active=TRUE`,x.LeaveTypeID,school).Scan(&leaveTypeCode,&systemLeaveTypeID)
 if errors.Is(e,pgx.ErrNoRows)||!validStaffLeaveTypeCode(leaveTypeCode){return nil,ErrStaffLeaveNotFound};if e!=nil{return nil,e}
 var overlap bool
 e=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND status IN ('pending','approved') AND daterange(start_date,effective_end_date,'[]') && daterange($3::date,$4::date,'[]'))`,school,x.StaffPrincipalID,x.StartDate,x.EndDate).Scan(&overlap)
 if e!=nil{return nil,e};if overlap{return nil,ErrStaffLeaveConflict}
 e=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests(school_id,staff_principal_id,leave_type_id,system_leave_type_id,start_date,end_date,duration_type,half_day_session,reason,status,created_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,'pending',$10) RETURNING id,created_at`,school,x.StaffPrincipalID,x.LeaveTypeID,systemLeaveTypeID,x.StartDate,x.EndDate,x.DurationType,x.HalfDaySession,x.Reason,actor).Scan(&x.ID,&x.CreatedAt)
 if e!=nil{return nil,leaveWriteError(e)}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,'staff.leave.requested','staff_leave_request',$3,'success',jsonb_build_object('staff_principal_id',$4::bigint,'leave_type_id',$5::bigint,'start_date',$6::date,'end_date',$7::date))`,actor,school,fmt.Sprint(x.ID),x.StaffPrincipalID,x.LeaveTypeID,x.StartDate,x.EndDate);e!=nil{return nil,e}
 if e=tx.Commit(ctx);e!=nil{return nil,e};return &x,nil
}
func(r *StaffLeaveRepository) Decide(ctx context.Context,actor,school,id int64,approve bool,comment *string) error {
 if r==nil||r.db==nil||actor<=0||school<=0{return ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.decide")!=nil{return ErrStaffLeaveAccessDenied}
 _,timezone,calendarErr:=staffLeaveCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return calendarErr}
 if e=lockAndVerifySchoolTimezone(ctx,tx,school,timezone);e!=nil{return e}
 if e=lockSchoolScheduleWrite(ctx,tx,school);e!=nil{return e}
 if id<=0{return ErrInvalidStaffLeave}
 comment,e=cleanOptional(comment,1000);if e!=nil{return e};if !approve&&comment==nil{return ErrInvalidStaffLeave}

 var applicant int64
 // Read the employee ID without locking the request row first. All operations
 // that mutate the leave timeline take the per-staff advisory lock before
 // locking a leave request, preventing a request-row/timeline lock inversion.
 e=tx.QueryRow(ctx,`
  SELECT staff_principal_id
    FROM staff_leave_requests
   WHERE id=$1 AND school_id=$2 AND status='pending'
 `,id,school).Scan(&applicant)
 if errors.Is(e,pgx.ErrNoRows){return ErrStaffLeaveNotFound};if e!=nil{return e}
 if applicant==actor{return ErrStaffLeaveAccessDenied}
 if _,e=tx.Exec(ctx,`SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`,school,applicant);e!=nil{return e}

 var lockedApplicant int64
 var startDate,endDate time.Time
 var duration,leaveCode string
 var session *string
 var systemTypeID int64
 e=tx.QueryRow(ctx,`
  SELECT q.staff_principal_id,q.start_date,q.end_date,q.duration_type,q.half_day_session,
         global_type.code,q.system_leave_type_id
    FROM staff_leave_requests q
    JOIN system_staff_leave_types global_type ON global_type.id=q.system_leave_type_id
   WHERE q.id=$1 AND q.school_id=$2 AND q.status='pending' AND global_type.is_active=TRUE
   FOR UPDATE OF q
 `,id,school).Scan(&lockedApplicant,&startDate,&endDate,&duration,&session,&leaveCode,&systemTypeID)
 if errors.Is(e,pgx.ErrNoRows){return ErrStaffLeaveNotFound};if e!=nil{return e}
 if lockedApplicant!=applicant{return ErrStaffLeaveConflict}

 // Check existing attendance before approval. The database V72 trigger acquires
 // every affected substitution slot lock during the status update below.
 if approve {
  var conflicts int
  e=tx.QueryRow(ctx,`
   SELECT COUNT(*)::integer
     FROM generate_series($3::date,$4::date,INTERVAL '1 day') AS days(day)
     JOIN staff_attendance_records a
       ON a.school_id=$1 AND a.staff_principal_id=$2 AND a.attendance_date=days.day::date
  `,school,applicant,startDate,endDate).Scan(&conflicts)
  if e!=nil{return e}
  if conflicts>0{return ErrStaffLeaveConflict}
 }
 status:="approved";action:="staff.leave.approved"
 if !approve {status="rejected";action="staff.leave.rejected"}
 tag,e:=tx.Exec(ctx,`UPDATE staff_leave_requests
  SET status=$3,decision_comment=$4,decided_by_principal_id=$5,decided_at=NOW(),updated_at=NOW()
  WHERE id=$1 AND school_id=$2 AND status='pending'`,id,school,status,comment,actor)
 if e!=nil{return leaveWriteError(e)}
 if tag.RowsAffected()!=1{return ErrStaffLeaveNotFound}

 if approve {
  // Acquire the staff-profile lock only after V72 has acquired the shared
  // substitution slot locks. This preserves the same lock order as coverage
  // creation and avoids profile/advisory lock inversion.
  if e=lockActiveStaffProfiles(ctx,tx,school,[]int64{applicant},startDate);e!=nil{return e}
  if e=ensureStaffAttendanceNotBeforeJoining(ctx,tx,school,applicant,endDate);e!=nil{return e}
  // One canonical request produces exactly one daily L projection per date.
  // The enclosing transaction makes multi-day projection and approval atomic.
  _,e=tx.Exec(ctx,`
   INSERT INTO staff_attendance_records
    (school_id,staff_principal_id,attendance_date,status,leave_type_code,
     leave_duration_type,leave_request_id,marked_by_principal_id,updated_by_principal_id)
   SELECT $1,$2,days.day::date,'leave',$5,$6,$7,$8,$8
     FROM generate_series($3::date,$4::date,INTERVAL '1 day') AS days(day)
  `,school,applicant,startDate,endDate,leaveCode,duration,id,actor)
  if e!=nil{return leaveWriteError(e)}
 }
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
  VALUES($1,$2,$3,'staff_leave_request',$4,'success',
   jsonb_build_object('status',$5::text,'staff_principal_id',$6::bigint,
    'start_date',$7::date,'end_date',$8::date,'duration_type',$9::text,
    'half_day_session',$10::text,'system_leave_type_id',$11::bigint))`,
  actor,school,action,fmt.Sprint(id),status,applicant,startDate,endDate,duration,session,systemTypeID);e!=nil{return e}
 if approve {
  if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
   SELECT $1,$2,'school.staff_attendance.leave_projected','staff_attendance_record',a.id::text,'success',
    jsonb_build_object('staff_principal_id',a.staff_principal_id,'attendance_date',a.attendance_date,
     'status','leave','leave_request_id',$3::bigint,'source','leave_approval')
    FROM staff_attendance_records a WHERE a.school_id=$2 AND a.leave_request_id=$3`,actor,school,id);e!=nil{return e}
 }
 return tx.Commit(ctx)
}
func(r *StaffLeaveRepository) Cancel(ctx context.Context,actor,school,id int64,reasons ...string)error{
 if r==nil||r.db==nil||actor<=0||school<=0{return ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.manage_requests")!=nil{return ErrStaffLeaveAccessDenied}
 today,timezone,calendarErr:=staffLeaveCalendarSnapshot(ctx,time.Now().UTC());if calendarErr!=nil{return calendarErr}
 if e=lockAndVerifySchoolTimezone(ctx,tx,school,timezone);e!=nil{return e}
 if e=lockSchoolScheduleWrite(ctx,tx,school);e!=nil{return e}
 if id<=0||len(reasons)>1{return ErrInvalidStaffLeave}
 reason:="";if len(reasons)==1{reason=strings.TrimSpace(reasons[0])}
 if len([]rune(reason))>1000{return ErrInvalidStaffLeave}

 // Capture the transition state before waiting on the staff timeline lock.
 // If a concurrent decision changes a pending request to approved while this
 // cancellation waits, do not reinterpret the original pending-cancel intent
 // as a new approved-leave cancellation (which requires a reason).
 // All mutations take the per-staff advisory lock before locking a request row.
 var applicant int64
 var observedStatus string
 e=tx.QueryRow(ctx,`SELECT staff_principal_id,status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,id,school).Scan(&applicant,&observedStatus)
 if errors.Is(e,pgx.ErrNoRows){return ErrStaffLeaveNotFound};if e!=nil{return e}
 if e=lockStaffLeaveTimeline(ctx,tx,school,applicant);e!=nil{return e}

 var status string
 var startDate,endDate time.Time
 var alreadyCancelled *time.Time
 e=tx.QueryRow(ctx,`SELECT status,start_date,end_date,cancelled_start_date
   FROM staff_leave_requests WHERE id=$1 AND school_id=$2 FOR UPDATE`,id,school).Scan(&status,&startDate,&endDate,&alreadyCancelled)
 if errors.Is(e,pgx.ErrNoRows){return ErrStaffLeaveNotFound};if e!=nil{return e}
 if status!=observedStatus{return ErrStaffLeaveNotFound}

 if status=="pending" {
  tag,e:=tx.Exec(ctx,`UPDATE staff_leave_requests SET status='cancelled',updated_at=NOW()
    WHERE id=$1 AND school_id=$2 AND status='pending'`,id,school)
  if e!=nil{return leaveWriteError(e)};if tag.RowsAffected()!=1{return ErrStaffLeaveNotFound}
  if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
    VALUES($1,$2,'staff.leave.cancelled','staff_leave_request',$3,'success',
      jsonb_build_object('status','cancelled','source','pending_request'))`,actor,school,fmt.Sprint(id));e!=nil{return e}
  return tx.Commit(ctx)
 }
 if status!="approved"||alreadyCancelled!=nil{return ErrStaffLeaveNotFound}

 todayDate,e:=parseStaffLeaveDate(today);if e!=nil{return ErrInvalidStaffLeave}
 if endDate.Before(todayDate){return ErrStaffLeaveCancellationNotAllowed}
 if reason==""{return ErrInvalidStaffLeave}

 cancelledStart:=todayDate
 if startDate.After(todayDate){cancelledStart=startDate}
 partial:=startDate.Before(todayDate)
 action:="staff.leave.cancelled"
 newStatus:="cancelled"
 if partial {action="staff.leave.partially_cancelled";newStatus="approved"}

 tag,e:=tx.Exec(ctx,`UPDATE staff_leave_requests
   SET status=$3,cancelled_start_date=$4,cancelled_end_date=$5,cancellation_reason=$6,
       cancelled_by_principal_id=$7,cancelled_at=NOW(),updated_at=NOW()
   WHERE id=$1 AND school_id=$2 AND status='approved' AND cancelled_start_date IS NULL`,
   id,school,newStatus,cancelledStart,endDate,reason,actor)
 if e!=nil{return leaveWriteError(e)};if tag.RowsAffected()!=1{return ErrStaffLeaveNotFound}

 // Remove only current/future projections; preserve all historical L rows.
 _,e=tx.Exec(ctx,`WITH removed AS (
    DELETE FROM staff_attendance_records
     WHERE school_id=$1 AND staff_principal_id=$2 AND leave_request_id=$3
       AND attendance_date >= $4::date
     RETURNING id,staff_principal_id,attendance_date
   )
   INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
   SELECT $5,$1,'school.staff_attendance.leave_projection_cancelled','staff_attendance_record',
     removed.id::text,'success',
     jsonb_build_object('staff_principal_id',removed.staff_principal_id,
       'attendance_date',removed.attendance_date,'leave_request_id',$3::bigint,
       'source','leave_cancellation')
   FROM removed`,school,applicant,id,cancelledStart,actor)
 if e!=nil{return e}

 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata)
   VALUES($1,$2,$3,'staff_leave_request',$4,'success',
     jsonb_build_object('original_start_date',$5::date,'original_end_date',$6::date,
       'cancelled_start_date',$7::date,'cancelled_end_date',$8::date,
       'effective_end_date',$7::date-1,'reason',$9::text,'partial',$10::boolean))`,
   actor,school,action,fmt.Sprint(id),startDate,endDate,cancelledStart,endDate,reason,partial);e!=nil{return e}
 return tx.Commit(ctx)
}
func(r *StaffLeaveRepository) ListHolidays(ctx context.Context,actor,school,academicYearID int64,from,to string,includeInactive bool)([]SchoolHoliday,error){
 if r==nil||r.db==nil||actor<=0||school<=0||academicYearID<=0{return nil,ErrInvalidStaffLeave}
 permission:="staff.holidays.read";if includeInactive{permission="staff.holidays.manage"};if authorizeGuardian(ctx,r.db,actor,school,permission)!=nil{return nil,ErrStaffLeaveAccessDenied}
 start,e:=parseStaffLeaveDate(from);if e!=nil{return nil,ErrInvalidStaffLeave};end,e:=parseStaffLeaveDate(to);if e!=nil||end.Before(start){return nil,ErrInvalidStaffLeave}
 rows,e:=r.db.Query(ctx,`SELECT id,COALESCE(academic_year_id,0),holiday_date::text,start_date::text,end_date::text,name,category,description,is_active
 FROM school_holidays WHERE school_id=$1 AND academic_year_id=$2 AND daterange(start_date,end_date,'[]') && daterange($3::date,$4::date,'[]')
 AND ($5::boolean=TRUE OR is_active=TRUE) ORDER BY start_date,end_date,name`,school,academicYearID,from,to,includeInactive);if e!=nil{return nil,e};defer rows.Close();out:=[]SchoolHoliday{}
 for rows.Next(){var x SchoolHoliday;if e=rows.Scan(&x.ID,&x.AcademicYearID,&x.HolidayDate,&x.StartDate,&x.EndDate,&x.Name,&x.Category,&x.Description,&x.IsActive);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(r *StaffLeaveRepository) SaveHoliday(ctx context.Context,actor,school,id int64,x SchoolHoliday)(*SchoolHoliday,error){
 if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.holidays.manage")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if x.StartDate=="" { x.StartDate=x.HolidayDate }; if x.EndDate=="" { x.EndDate=x.StartDate }
 startDate,e:=parseStaffLeaveDate(x.StartDate);if e!=nil||x.AcademicYearID<=0{return nil,ErrInvalidStaffLeave}
 endDate,e:=parseStaffLeaveDate(x.EndDate);if e!=nil||endDate.Before(startDate){return nil,ErrInvalidStaffLeave}
 var yearStart,yearEnd time.Time
 e=tx.QueryRow(ctx,`SELECT starts_on,ends_on FROM academic_years WHERE id=$1 AND school_id=$2`,x.AcademicYearID,school).Scan(&yearStart,&yearEnd)
 if errors.Is(e,pgx.ErrNoRows){return nil,ErrInvalidStaffLeave};if e!=nil{return nil,e}
 if startDate.Before(yearStart)||endDate.After(yearEnd){return nil,ErrInvalidStaffLeave}
 x.HolidayDate=x.StartDate
 x.Name=strings.TrimSpace(x.Name);if len([]rune(x.Name))<2||len([]rune(x.Name))>160{return nil,ErrInvalidStaffLeave};x.Category=strings.TrimSpace(x.Category);if x.Category==""{x.Category="other"};if !validSchoolHolidayCategory(x.Category){return nil,ErrInvalidStaffLeave};desc,e:=cleanOptional(x.Description,1000);if e!=nil{return nil,e};x.Description=desc
 if id==0{e=tx.QueryRow(ctx,`INSERT INTO school_holidays(school_id,academic_year_id,holiday_date,start_date,end_date,name,category,description,is_active,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$10) RETURNING id`,school,x.AcademicYearID,x.HolidayDate,x.StartDate,x.EndDate,x.Name,x.Category,x.Description,x.IsActive,actor).Scan(&x.ID)}else{e=tx.QueryRow(ctx,`UPDATE school_holidays SET academic_year_id=$3,holiday_date=$4,start_date=$5,end_date=$6,name=$7,category=$8,description=$9,is_active=$10,updated_by_principal_id=$11,updated_at=NOW() WHERE id=$1 AND school_id=$2 RETURNING id`,id,school,x.AcademicYearID,x.HolidayDate,x.StartDate,x.EndDate,x.Name,x.Category,x.Description,x.IsActive,actor).Scan(&x.ID)}
 if e!=nil{return nil,leaveWriteError(e)};action:="school.holiday.created";if id!=0{action="school.holiday.updated"}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,$3,'school_holiday',$4,'success',jsonb_build_object('holiday_date',$5::date,'start_date',$5::date,'end_date',$6::date,'academic_year_id',$7::bigint,'is_active',$8::boolean,'category',$9::text))`,actor,school,action,fmt.Sprint(x.ID),x.StartDate,x.EndDate,x.AcademicYearID,x.IsActive,x.Category);e!=nil{return nil,e}
 if e=tx.Commit(ctx);e!=nil{return nil,e};return &x,nil
}
