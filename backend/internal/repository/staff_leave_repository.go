package repository

import (
 "context"
 "errors"
 "fmt"
 "strings"
 "time"

 "github.com/jackc/pgx/v5"
 "github.com/jackc/pgx/v5/pgconn"
)

var (
 ErrStaffLeaveAccessDenied = errors.New("staff leave access denied")
 ErrStaffLeaveNotFound = errors.New("staff leave record not found")
 ErrStaffLeaveConflict = errors.New("staff leave request conflicts with another request")
 ErrInvalidStaffLeave = errors.New("invalid staff leave data")
)

type StaffLeaveType struct {
 ID int64 `json:"id"`
 Code string `json:"code"`
 Name string `json:"name"`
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
}
type SchoolHoliday struct {
 ID int64 `json:"id"`
 HolidayDate string `json:"holiday_date"`
 Name string `json:"name"`
 Description *string `json:"description,omitempty"`
 IsActive bool `json:"is_active"`
}
type StaffLeaveRepository struct{ db repositoryDB }
func NewStaffLeaveRepository(db repositoryDB)*StaffLeaveRepository{return &StaffLeaveRepository{db:db}}

func leaveWriteError(err error)error{
 var p *pgconn.PgError
 if errors.As(err,&p){switch p.Code{case "23505","23P01":return ErrStaffLeaveConflict;case "23503","23514","22001","22007":return ErrInvalidStaffLeave}}
 if errors.Is(err,pgx.ErrNoRows){return ErrStaffLeaveNotFound}
 return err
}
func cleanOptional(v *string,max int)(*string,error){
 if v==nil{return nil,nil}; s:=strings.TrimSpace(*v);if s==""{return nil,nil};if len([]rune(s))>max{return nil,ErrInvalidStaffLeave};return &s,nil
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
 rows,e:=r.db.Query(ctx,`SELECT id,system_code,
 CASE system_code
  WHEN 'CL' THEN 'Casual Leave'
  WHEN 'SL' THEN 'Sick / Medical Leave'
  WHEN 'EL' THEN 'Earned Leave'
  WHEN 'SCL' THEN 'Special Casual Leave'
  WHEN 'CO' THEN 'Compensatory Off'
  WHEN 'ML' THEN 'Maternity Leave'
  WHEN 'PL' THEN 'Paternity Leave'
  WHEN 'CCL' THEN 'Child Care Leave'
  WHEN 'DL' THEN 'Duty Leave'
  WHEN 'OL' THEN 'Other Leave'
 END,
 is_paid,requires_approval,TRUE
 FROM staff_leave_types
 WHERE school_id=$1 AND system_code IN ('CL','SL','EL','SCL','CO','ML','PL','CCL','DL','OL')
 ORDER BY CASE system_code WHEN 'CL' THEN 1 WHEN 'SL' THEN 2 WHEN 'EL' THEN 3 WHEN 'SCL' THEN 4 WHEN 'CO' THEN 5 WHEN 'ML' THEN 6 WHEN 'PL' THEN 7 WHEN 'CCL' THEN 8 WHEN 'DL' THEN 9 WHEN 'OL' THEN 10 END,id`,school);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StaffLeaveType{};for rows.Next(){var x StaffLeaveType;if e=rows.Scan(&x.ID,&x.Code,&x.Name,&x.IsPaid,&x.RequiresApproval,&x.IsActive);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(r *StaffLeaveRepository) SaveType(ctx context.Context,actor,school,id int64,x StaffLeaveType)(*StaffLeaveType,error){
 x.Name=strings.TrimSpace(x.Name);if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.manage_types")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if len([]rune(x.Name))<2||len([]rune(x.Name))>100{return nil,ErrInvalidStaffLeave}
 if id==0{e=tx.QueryRow(ctx,`INSERT INTO staff_leave_types(school_id,name,is_paid,requires_approval,is_active,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$6) RETURNING id`,school,x.Name,x.IsPaid,x.RequiresApproval,x.IsActive,actor).Scan(&x.ID)}else{e=tx.QueryRow(ctx,`UPDATE staff_leave_types SET name=$3,is_paid=$4,requires_approval=$5,is_active=$6,updated_by_principal_id=$7,updated_at=NOW() WHERE id=$1 AND school_id=$2 RETURNING id`,id,school,x.Name,x.IsPaid,x.RequiresApproval,x.IsActive,actor).Scan(&x.ID)}
 if e!=nil{return nil,leaveWriteError(e)}
 action:="staff.leave_type.created";if id!=0{action="staff.leave_type.updated"}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,$3,'staff_leave_type',$4,'success',jsonb_build_object('is_active',$5::boolean))`,actor,school,action,fmt.Sprint(x.ID),x.IsActive);e!=nil{return nil,e}
 if e=tx.Commit(ctx);e!=nil{return nil,e};return &x,nil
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
 if r==nil||r.db==nil{return nil,ErrInvalidStaffLeave};if authorizeGuardian(ctx,r.db,actor,school,"staff.leave.read")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if err:=validateStaffLeaveRequestDateFilters(onDate,fromDate,toDate);err!=nil{return nil,err}
 rows,e:=r.db.Query(ctx,`SELECT q.id,q.staff_principal_id,sp.employee_code,sp.full_name,q.leave_type_id,
 CASE COALESCE(t.system_code,'')
  WHEN 'CL' THEN 'Casual Leave'
  WHEN 'SL' THEN 'Sick / Medical Leave'
  WHEN 'EL' THEN 'Earned Leave'
  WHEN 'SCL' THEN 'Special Casual Leave'
  WHEN 'CO' THEN 'Compensatory Off'
  WHEN 'ML' THEN 'Maternity Leave'
  WHEN 'PL' THEN 'Paternity Leave'
  WHEN 'CCL' THEN 'Child Care Leave'
  WHEN 'DL' THEN 'Duty Leave'
  WHEN 'OL' THEN 'Other Leave'
  ELSE t.name
 END,q.start_date::text,q.end_date::text,q.duration_type,q.half_day_session,q.reason,q.status,q.decision_comment,u.username,q.decided_at,q.created_at FROM staff_leave_requests q JOIN staff_profiles sp ON sp.principal_id=q.staff_principal_id AND sp.school_id=q.school_id JOIN staff_leave_types t ON t.id=q.leave_type_id AND t.school_id=q.school_id LEFT JOIN users u ON u.principal_id=q.decided_by_principal_id AND u.school_id=q.school_id WHERE q.school_id=$1 AND ($2='' OR q.status=$2) AND ($3=0 OR q.staff_principal_id=$3) AND (NULLIF($4,'') IS NULL OR daterange(q.start_date,q.end_date,'[]') @> NULLIF($4,'')::date) AND (NULLIF($5,'') IS NULL OR daterange(q.start_date,q.end_date,'[]') && daterange(NULLIF($5,'')::date,NULLIF($6,'')::date,'[]')) ORDER BY q.start_date DESC,q.id DESC`,school,status,staffID,onDate,fromDate,toDate);if e!=nil{return nil,e};defer rows.Close()
 out:=[]StaffLeaveRequest{};for rows.Next(){var x StaffLeaveRequest;if e=rows.Scan(&x.ID,&x.StaffPrincipalID,&x.EmployeeCode,&x.StaffName,&x.LeaveTypeID,&x.LeaveTypeName,&x.StartDate,&x.EndDate,&x.DurationType,&x.HalfDaySession,&x.Reason,&x.Status,&x.DecisionComment,&x.DecidedByUsername,&x.DecidedAt,&x.CreatedAt);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(r *StaffLeaveRepository) CreateRequest(ctx context.Context,actor,school int64,x StaffLeaveRequest)(*StaffLeaveRequest,error){
 if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.manage_requests")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if x.StaffPrincipalID<=0||x.LeaveTypeID<=0{return nil,ErrInvalidStaffLeave}
 start,e:=parseStaffLeaveDate(x.StartDate);if e!=nil{return nil,ErrInvalidStaffLeave};end,e:=parseStaffLeaveDate(x.EndDate);if e!=nil||end.Before(start){return nil,ErrInvalidStaffLeave}
 x.DurationType=strings.TrimSpace(x.DurationType);x.Reason=strings.TrimSpace(x.Reason)
 if len([]rune(x.Reason))==0||len([]rune(x.Reason))>1000{return nil,ErrInvalidStaffLeave}
 if x.DurationType=="half_day"{if !start.Equal(end)||x.HalfDaySession==nil||(*x.HalfDaySession!="first_half"&&*x.HalfDaySession!="second_half"){return nil,ErrInvalidStaffLeave}}else if x.DurationType=="full_day"{x.HalfDaySession=nil}else{return nil,ErrInvalidStaffLeave}
 // Serialize overlap checks per school/staff so simultaneous submissions cannot both pass.
 if _,e=tx.Exec(ctx,`SELECT pg_advisory_xact_lock(hashtextextended($1::bigint::text || ':' || $2::bigint::text,0))`,school,x.StaffPrincipalID);e!=nil{return nil,e}
 // Hold a shared row lock until the request and its audit event commit. A concurrent
 // employment inactivation must wait, or complete first and make this check fail.
 var activeProfileID int64
 e=tx.QueryRow(ctx,`SELECT principal_id FROM staff_profiles WHERE principal_id=$1 AND school_id=$2 AND employment_status='active' FOR SHARE`,x.StaffPrincipalID,school).Scan(&activeProfileID)
 if errors.Is(e,pgx.ErrNoRows){return nil,ErrStaffLeaveNotFound};if e!=nil{return nil,e}
 var leaveTypeCode string
 e=tx.QueryRow(ctx,`SELECT COALESCE(system_code,'') FROM staff_leave_types WHERE id=$1 AND school_id=$2`,x.LeaveTypeID,school).Scan(&leaveTypeCode)
 if errors.Is(e,pgx.ErrNoRows)||!validStaffLeaveTypeCode(leaveTypeCode){return nil,ErrStaffLeaveNotFound};if e!=nil{return nil,e}
 var overlap bool
 e=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND status IN ('pending','approved') AND daterange(start_date,end_date,'[]') && daterange($3::date,$4::date,'[]'))`,school,x.StaffPrincipalID,x.StartDate,x.EndDate).Scan(&overlap)
 if e!=nil{return nil,e};if overlap{return nil,ErrStaffLeaveConflict}
 e=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests(school_id,staff_principal_id,leave_type_id,start_date,end_date,duration_type,half_day_session,reason,status,created_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$7,$8,'pending',$9) RETURNING id,created_at`,school,x.StaffPrincipalID,x.LeaveTypeID,x.StartDate,x.EndDate,x.DurationType,x.HalfDaySession,x.Reason,actor).Scan(&x.ID,&x.CreatedAt)
 if e!=nil{return nil,leaveWriteError(e)}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,'staff.leave.requested','staff_leave_request',$3,'success',jsonb_build_object('staff_principal_id',$4::bigint,'leave_type_id',$5::bigint,'start_date',$6::date,'end_date',$7::date))`,actor,school,fmt.Sprint(x.ID),x.StaffPrincipalID,x.LeaveTypeID,x.StartDate,x.EndDate);e!=nil{return nil,e}
 if e=tx.Commit(ctx);e!=nil{return nil,e};return &x,nil
}
func(r *StaffLeaveRepository) Decide(ctx context.Context,actor,school,id int64,approve bool,comment *string)(error){
 if r==nil||r.db==nil||actor<=0||school<=0{return ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.decide")!=nil{return ErrStaffLeaveAccessDenied}
 if id<=0{return ErrInvalidStaffLeave}
 comment,e=cleanOptional(comment,1000);if e!=nil{return e};if !approve&&comment==nil{return ErrInvalidStaffLeave}
 var applicant int64
 e=tx.QueryRow(ctx,`SELECT staff_principal_id FROM staff_leave_requests WHERE id=$1 AND school_id=$2 AND status='pending' FOR UPDATE`,id,school).Scan(&applicant)
 if errors.Is(e,pgx.ErrNoRows){return ErrStaffLeaveNotFound};if e!=nil{return e};if applicant==actor{return ErrStaffLeaveAccessDenied}
 status:="approved";action:="staff.leave.approved";if !approve{status="rejected";action="staff.leave.rejected"}
 _,e=tx.Exec(ctx,`UPDATE staff_leave_requests SET status=$3,decision_comment=$4,decided_by_principal_id=$5,decided_at=NOW(),updated_at=NOW() WHERE id=$1 AND school_id=$2`,id,school,status,comment,actor);if e!=nil{return leaveWriteError(e)}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,$3,'staff_leave_request',$4,'success',jsonb_build_object('status',$5::text))`,actor,school,action,fmt.Sprint(id),status);e!=nil{return e}
 return tx.Commit(ctx)
}
func(r *StaffLeaveRepository) Cancel(ctx context.Context,actor,school,id int64)error{
 if r==nil||r.db==nil||actor<=0||school<=0{return ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.leave.manage_requests")!=nil{return ErrStaffLeaveAccessDenied}
 if id<=0{return ErrInvalidStaffLeave}
 tag,e:=tx.Exec(ctx,`UPDATE staff_leave_requests SET status='cancelled',updated_at=NOW() WHERE id=$1 AND school_id=$2 AND status='pending'`,id,school);if e!=nil{return e};if tag.RowsAffected()!=1{return ErrStaffLeaveNotFound}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome) VALUES($1,$2,'staff.leave.cancelled','staff_leave_request',$3,'success')`,actor,school,fmt.Sprint(id));e!=nil{return e};return tx.Commit(ctx)
}
func(r *StaffLeaveRepository) ListHolidays(ctx context.Context,actor,school int64,from,to string,includeInactive bool)([]SchoolHoliday,error){
 if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 permission:="staff.holidays.read";if includeInactive{permission="staff.holidays.manage"};if authorizeGuardian(ctx,r.db,actor,school,permission)!=nil{return nil,ErrStaffLeaveAccessDenied}
 start,e:=parseStaffLeaveDate(from);if e!=nil{return nil,ErrInvalidStaffLeave};end,e:=parseStaffLeaveDate(to);if e!=nil||end.Before(start)||end.Sub(start)>366*24*time.Hour{return nil,ErrInvalidStaffLeave}
 rows,e:=r.db.Query(ctx,`SELECT id,holiday_date::text,name,description,is_active FROM school_holidays WHERE school_id=$1 AND holiday_date BETWEEN $2::date AND $3::date AND ($4::boolean=TRUE OR is_active=TRUE) ORDER BY holiday_date,name`,school,from,to,includeInactive);if e!=nil{return nil,e};defer rows.Close();out:=[]SchoolHoliday{}
 for rows.Next(){var x SchoolHoliday;if e=rows.Scan(&x.ID,&x.HolidayDate,&x.Name,&x.Description,&x.IsActive);e!=nil{return nil,e};out=append(out,x)};return out,rows.Err()
}
func(r *StaffLeaveRepository) SaveHoliday(ctx context.Context,actor,school,id int64,x SchoolHoliday)(*SchoolHoliday,error){
 if r==nil||r.db==nil||actor<=0||school<=0{return nil,ErrInvalidStaffLeave}
 tx,e:=r.db.Begin(ctx);if e!=nil{return nil,e};defer func(){_=tx.Rollback(ctx)}()
 if authorizeGuardian(ctx,tx,actor,school,"staff.holidays.manage")!=nil{return nil,ErrStaffLeaveAccessDenied}
 if _,e=parseStaffLeaveDate(x.HolidayDate);e!=nil{return nil,ErrInvalidStaffLeave}
 x.Name=strings.TrimSpace(x.Name);if len([]rune(x.Name))<2||len([]rune(x.Name))>160{return nil,ErrInvalidStaffLeave};desc,e:=cleanOptional(x.Description,1000);if e!=nil{return nil,e};x.Description=desc
 if id==0{e=tx.QueryRow(ctx,`INSERT INTO school_holidays(school_id,holiday_date,name,description,is_active,created_by_principal_id,updated_by_principal_id) VALUES($1,$2,$3,$4,$5,$6,$6) RETURNING id`,school,x.HolidayDate,x.Name,x.Description,x.IsActive,actor).Scan(&x.ID)}else{e=tx.QueryRow(ctx,`UPDATE school_holidays SET holiday_date=$3,name=$4,description=$5,is_active=$6,updated_by_principal_id=$7,updated_at=NOW() WHERE id=$1 AND school_id=$2 RETURNING id`,id,school,x.HolidayDate,x.Name,x.Description,x.IsActive,actor).Scan(&x.ID)}
 if e!=nil{return nil,leaveWriteError(e)};action:="school.holiday.created";if id!=0{action="school.holiday.updated"}
 if _,e=tx.Exec(ctx,`INSERT INTO audit_events(actor_principal_id,school_id,action,resource_type,resource_id,outcome,metadata) VALUES($1,$2,$3,'school_holiday',$4,'success',jsonb_build_object('holiday_date',$5::date,'is_active',$6::boolean))`,actor,school,action,fmt.Sprint(x.ID),x.HolidayDate,x.IsActive);e!=nil{return nil,e}
 if e=tx.Commit(ctx);e!=nil{return nil,e};return &x,nil
}
