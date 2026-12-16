package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

    "school-management-system/internal/schooltime"

	"github.com/jackc/pgx/v5/pgxpool"
)

type staffLeaveIntegrationFixture struct {
	pool *pgxpool.Pool
	repo *StaffLeaveRepository
	ctx context.Context
	schoolID int64
	academicYearID int64
	adminPrincipalID int64
	staffPrincipalID int64
	leaveTypeID int64
}

func newStaffLeaveIntegrationFixture(t *testing.T) *staffLeaveIntegrationFixture {
	t.Helper()
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)

	var adminPrincipalID, schoolID int64
	if err := pool.QueryRow(ctx, `SELECT principal_id,school_id FROM users WHERE id=$1`, userID).Scan(&adminPrincipalID,&schoolID); err != nil {
		t.Fatalf("load School Admin fixture identity: %v",err)
	}
	if _, err := pool.Exec(ctx, `UPDATE public.schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure staff leave fixture timezone: %v", err)
	}
	calendar, err := schooltime.NewCalendar("Asia/Kolkata")
	if err != nil { t.Fatalf("create staff leave fixture calendar: %v", err) }
	ctx, err = schooltime.WithCalendar(ctx, calendar)
	if err != nil { t.Fatalf("attach staff leave fixture calendar: %v", err) }
	var academicYearID int64
	suffix:=fmt.Sprint(time.Now().UnixNano())
	fixtureLocation, err := time.LoadLocation("Asia/Kolkata")
	if err != nil { t.Fatalf("load staff leave fixture timezone: %v", err) }
	fixtureYear := time.Now().In(fixtureLocation).Year() + 1
	fixtureYearStart := fmt.Sprintf("%04d-01-01", fixtureYear)
	fixtureYearEnd := fmt.Sprintf("%04d-12-31", fixtureYear)
	if err := pool.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'planned',FALSE) RETURNING id`, schoolID, "Leave Integration AY "+suffix, fixtureYearStart, fixtureYearEnd).Scan(&academicYearID); err != nil {
		t.Fatalf("create holiday Academic Year fixture: %v", err)
	}
	platformAdminID := ensurePlatformAdminLifecycleActor(t,pool)
	var roleID int64
	if err := pool.QueryRow(ctx,`SELECT id FROM roles WHERE school_id=$1 AND role_key='school_admin' AND principal_type='staff' AND scope_type='school' AND is_system=TRUE`,schoolID).Scan(&roleID); err != nil {
		t.Fatalf("load School Admin role: %v",err)
	}
	if _,err := pool.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3) ON CONFLICT DO NOTHING`,adminPrincipalID,roleID,platformAdminID);err!=nil{
		t.Fatalf("grant School Admin fixture role: %v",err)
	}
	if _,err:=pool.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status) VALUES($1,$2,$3,$4,'School Administrator','9876543210','active')`,adminPrincipalID,schoolID,"LEAVE-ADMIN-"+suffix,"Leave Test Admin");err!=nil{
		t.Fatalf("create admin employee profile: %v",err)
	}
	var staffPrincipalID int64
	if err:=pool.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,schoolID,"leave-staff-"+suffix).Scan(&staffPrincipalID);err!=nil{
		t.Fatalf("create leave applicant account: %v",err)
	}
	if _,err:=pool.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status) VALUES($1,$2,$3,'Leave Applicant','Teacher','9876543211','active')`,staffPrincipalID,schoolID,"LEAVE-STAFF-"+suffix);err!=nil{
		t.Fatalf("create leave applicant profile: %v",err)
	}
	repo:=NewStaffLeaveRepository(pool)
	var leaveTypeID int64
	if err:=pool.QueryRow(ctx,`SELECT id FROM staff_leave_types WHERE school_id=$1 AND system_code='CL' AND is_active=TRUE`,schoolID).Scan(&leaveTypeID);err!=nil{
		t.Fatalf("load shared Casual Leave catalogue mapping: %v",err)
	}
	return &staffLeaveIntegrationFixture{pool:pool,repo:repo,ctx:ctx,schoolID:schoolID,academicYearID:academicYearID,adminPrincipalID:adminPrincipalID,staffPrincipalID:staffPrincipalID,leaveTypeID:leaveTypeID}
}


func staffLeaveFixtureYear() int {
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil { panic(err) }
	return time.Now().In(location).Year() + 1
}

func staffLeaveFixtureDate(month, day int) string {
	return fmt.Sprintf("%04d-%02d-%02d", staffLeaveFixtureYear(), month, day)
}


func staffLeaveFixtureOffsetDate(days int) time.Time {
	location, err := time.LoadLocation("Asia/Kolkata")
	if err != nil { panic(err) }
	return time.Date(staffLeaveFixtureYear(), time.January, 1, 0, 0, 0, 0, location).AddDate(0, 0, days)
}

func (f *staffLeaveIntegrationFixture) request(t *testing.T,staffID int64,start,end string) *StaffLeaveRequest {
	t.Helper()
	item,err:=f.repo.CreateRequest(f.ctx,f.adminPrincipalID,f.schoolID,StaffLeaveRequest{StaffPrincipalID:staffID,LeaveTypeID:f.leaveTypeID,StartDate:start,EndDate:end,DurationType:"full_day",Reason:"Integration test leave"})
	if err!=nil{t.Fatalf("create leave request: %v",err)}
	return item
}

func TestStaffLeaveWorkflowPostgresIntegration(t *testing.T) {
	f:=newStaffLeaveIntegrationFixture(t)

	t.Run("concurrent overlapping requests serialize and only one succeeds",func(t *testing.T){
		start:=staffLeaveFixtureOffsetDate(30).Format("2006-01-02")
		end:=staffLeaveFixtureOffsetDate(31).Format("2006-01-02")
		type result struct{err error}
		results:=make(chan result,2)
		startGate:=make(chan struct{})
		// Run two independent pool transactions at the same instant.
		for i:=0;i<2;i++{
			go func(){
				<-startGate
				_,err:=f.repo.CreateRequest(f.ctx,f.adminPrincipalID,f.schoolID,StaffLeaveRequest{StaffPrincipalID:f.staffPrincipalID,LeaveTypeID:f.leaveTypeID,StartDate:start,EndDate:end,DurationType:"full_day",Reason:"Concurrent overlap"})
				results<-result{err:err}
			}()
		}
		close(startGate)
		var succeeded,conflicted int
		for i:=0;i<2;i++{
			got:=<-results
			switch{
			case got.err==nil:succeeded++
			case errors.Is(got.err,ErrStaffLeaveConflict):conflicted++
			default:t.Fatalf("unexpected concurrent leave result: %v",got.err)
			}
		}
		if succeeded!=1||conflicted!=1{t.Fatalf("concurrent outcomes success=%d conflict=%d; want 1 each",succeeded,conflicted)}
	})

	t.Run("authorization precedes leave decision and leave-type validation",func(t *testing.T){
		invalidComment:="   "
		if err:=f.repo.Decide(f.ctx,f.staffPrincipalID,f.schoolID,0,true,&invalidComment);!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("unauthorized decision with invalid ID/comment error=%v, want access denied",err)
		}
		if _,err:=f.repo.SaveType(f.ctx,f.staffPrincipalID,f.schoolID,0,StaffLeaveType{Name:"x",IsActive:true});!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("unauthorized leave-type create with invalid name error=%v, want access denied",err)
		}
		if err:=f.repo.Cancel(f.ctx,f.staffPrincipalID,f.schoolID,0);!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("unauthorized cancellation with invalid ID error=%v, want access denied",err)
		}
	})

	t.Run("decision permission self approval and audit",func(t *testing.T){
		request:=f.request(t,f.staffPrincipalID,staffLeaveFixtureOffsetDate(40).Format("2006-01-02"),staffLeaveFixtureOffsetDate(40).Format("2006-01-02"))
		if err:=f.repo.Decide(f.ctx,f.staffPrincipalID,f.schoolID,request.ID,true,nil);!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("unauthorized staff decision error=%v, want access denied",err)
		}
		if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,true,nil);err!=nil{t.Fatalf("School Admin approval failed: %v",err)}
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,request.ID,f.schoolID).Scan(&status);err!=nil{t.Fatalf("read approved leave status: %v",err)}
		if status!="approved"{t.Fatalf("leave status=%q want approved",status)}
		var auditCount int
		if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.leave.approved' AND resource_id=$3`,f.schoolID,f.adminPrincipalID,fmt.Sprint(request.ID)).Scan(&auditCount);err!=nil{t.Fatalf("count approval audit: %v",err)}
		if auditCount!=1{t.Fatalf("approval audit count=%d want=1",auditCount)}
	})

	t.Run("self approval is denied",func(t *testing.T){
		request:=f.request(t,f.adminPrincipalID,staffLeaveFixtureOffsetDate(45).Format("2006-01-02"),staffLeaveFixtureOffsetDate(45).Format("2006-01-02"))
		if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,true,nil);!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("self-approval error=%v, want access denied",err)
		}
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1`,request.ID).Scan(&status);err!=nil{t.Fatalf("read self-approval status: %v",err)}
		if status!="pending"{t.Fatalf("self-approved request status=%q want pending",status)}
	})
	t.Run("concurrent approval and rejection permit exactly one terminal decision",func(t *testing.T){
		day:=staffLeaveFixtureOffsetDate(47).Format("2006-01-02")
		request:=f.request(t,f.staffPrincipalID,day,day)
		type decisionResult struct { approve bool; err error }
		start:=make(chan struct{})
		results:=make(chan decisionResult,2)
		for _,approve:=range []bool{true,false} {
			go func(approve bool){
				<-start
				comment:="Concurrent rejection"
				var commentPtr *string
				if !approve { commentPtr=&comment }
				err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,approve,commentPtr)
				results<-decisionResult{approve:approve,err:err}
			}(approve)
		}
		close(start)
		successes,stale:=0,0
		for i:=0;i<2;i++ {
			result:=<-results
			switch {
			case result.err==nil: successes++
			case errors.Is(result.err,ErrStaffLeaveNotFound): stale++
			default: t.Fatalf("unexpected concurrent leave decision error (approve=%v): %v",result.approve,result.err)
			}
		}
		if successes!=1||stale!=1 { t.Fatalf("concurrent decision outcomes success=%d stale=%d; want 1 each",successes,stale) }
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,request.ID,f.schoolID).Scan(&status);err!=nil{t.Fatalf("read terminal leave decision: %v",err)}
		if status!="approved"&&status!="rejected" { t.Fatalf("final leave status=%q; want approved or rejected",status) }
		var auditCount int
		if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_leave_request' AND resource_id=$2 AND action IN ('staff.leave.approved','staff.leave.rejected')`,f.schoolID,fmt.Sprint(request.ID)).Scan(&auditCount);err!=nil{t.Fatalf("count terminal decision audit events: %v",err)}
		if auditCount!=1 { t.Fatalf("terminal decision audit events=%d want=1",auditCount) }
	})

	t.Run("school admin cannot mutate the central leave catalogue", func(t *testing.T) {
		var originalName string
		var originalActive bool
		if err := f.pool.QueryRow(f.ctx, `SELECT name,is_active FROM staff_leave_types WHERE id=$1 AND school_id=$2`, f.leaveTypeID, f.schoolID).Scan(&originalName,&originalActive); err != nil {
			t.Fatalf("load canonical leave type: %v", err)
		}
		create, err := f.repo.SaveType(f.ctx, f.adminPrincipalID, f.schoolID, 0, StaffLeaveType{Name:"School Custom Leave",IsPaid:true,RequiresApproval:true,IsActive:true})
		if create != nil || !errors.Is(err, ErrStaffLeaveAccessDenied) {
			t.Fatalf("school leave type create returned %+v, err=%v; want access denied", create, err)
		}
		update, err := f.repo.SaveType(f.ctx, f.adminPrincipalID, f.schoolID, f.leaveTypeID, StaffLeaveType{Name:"Renamed CL",IsPaid:true,RequiresApproval:true,IsActive:true})
		if update != nil || !errors.Is(err, ErrStaffLeaveAccessDenied) {
			t.Fatalf("school leave type update returned %+v, err=%v; want access denied", update, err)
		}
		deactivate, err := f.repo.SaveType(f.ctx, f.adminPrincipalID, f.schoolID, f.leaveTypeID, StaffLeaveType{Name:originalName,IsPaid:true,RequiresApproval:true,IsActive:false})
		if deactivate != nil || !errors.Is(err, ErrStaffLeaveAccessDenied) {
			t.Fatalf("school leave type deactivation returned %+v, err=%v; want access denied", deactivate, err)
		}
		var currentName string
		var currentActive bool
		if err := f.pool.QueryRow(f.ctx, `SELECT name,is_active FROM staff_leave_types WHERE id=$1 AND school_id=$2`, f.leaveTypeID, f.schoolID).Scan(&currentName,&currentActive); err != nil {
			t.Fatalf("reload canonical leave type after rejected mutations: %v", err)
		}
		if currentName != originalName || currentActive != originalActive {
			t.Fatalf("central catalogue mapping changed after rejected mutation: name=%q active=%v; want %q/%v", currentName,currentActive,originalName,originalActive)
		}
	})

	t.Run("request creation audit failure rolls back the request",func(t *testing.T){
		start:=staffLeaveFixtureOffsetDate(49).Format("2006-01-02")
		if _,err:=f.pool.Exec(f.ctx,`CREATE OR REPLACE FUNCTION public.test_staff_leave_request_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $body$ BEGIN IF NEW.action='staff.leave.requested' THEN RAISE EXCEPTION 'forced request audit failure'; END IF; RETURN NEW; END; $body$`);err!=nil{t.Fatalf("create request audit failure function: %v",err)}
		if _,err:=f.pool.Exec(f.ctx,`CREATE TRIGGER trg_test_staff_leave_request_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_leave_request_audit_failure()`);err!=nil{t.Fatalf("create request audit failure trigger: %v",err)}
		t.Cleanup(func(){_,_=f.pool.Exec(context.Background(),`DROP TRIGGER IF EXISTS trg_test_staff_leave_request_audit_failure ON public.audit_events`);_,_=f.pool.Exec(context.Background(),`DROP FUNCTION IF EXISTS public.test_staff_leave_request_audit_failure()`)})
		_,err:=f.repo.CreateRequest(f.ctx,f.adminPrincipalID,f.schoolID,StaffLeaveRequest{StaffPrincipalID:f.staffPrincipalID,LeaveTypeID:f.leaveTypeID,StartDate:start,EndDate:start,DurationType:"full_day",Reason:"Audit rollback request"})
		if err==nil{t.Fatal("leave request creation unexpectedly succeeded when audit insert failed")}
		var requestCount,auditCount int
		if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND start_date=$3::date AND reason='Audit rollback request'`,f.schoolID,f.staffPrincipalID,start).Scan(&requestCount);err!=nil{t.Fatalf("count requests after audit failure: %v",err)}
		if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.leave.requested' AND metadata->>'staff_principal_id'=$3 AND metadata->>'start_date'=$4`,f.schoolID,f.adminPrincipalID,fmt.Sprint(f.staffPrincipalID),start).Scan(&auditCount);err!=nil{t.Fatalf("count request audit events after failure: %v",err)}
		if requestCount!=0||auditCount!=0{t.Fatalf("request audit failure left partial state: request rows=%d audit rows=%d; want both zero",requestCount,auditCount)}
	})
	t.Run("audit failure rolls back leave decision",func(t *testing.T){
		request:=f.request(t,f.staffPrincipalID,staffLeaveFixtureOffsetDate(50).Format("2006-01-02"),staffLeaveFixtureOffsetDate(50).Format("2006-01-02"))
		const triggerName="trg_test_staff_leave_reject_audit_failure"
		const functionName="test_staff_leave_reject_audit_failure"
		if _,err:=f.pool.Exec(f.ctx,`CREATE OR REPLACE FUNCTION public.test_staff_leave_reject_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action='staff.leave.rejected' THEN RAISE EXCEPTION 'forced audit failure'; END IF; RETURN NEW; END $$`);err!=nil{t.Fatalf("create audit failure function: %v",err)}
		if _,err:=f.pool.Exec(f.ctx,`CREATE TRIGGER trg_test_staff_leave_reject_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_leave_reject_audit_failure()`);err!=nil{t.Fatalf("create audit failure trigger: %v",err)}
		t.Cleanup(func(){_,_=f.pool.Exec(context.Background(),`DROP TRIGGER IF EXISTS trg_test_staff_leave_reject_audit_failure ON public.audit_events`);_,_=f.pool.Exec(context.Background(),`DROP FUNCTION IF EXISTS public.test_staff_leave_reject_audit_failure()`)})
		comment:="Rejected in integration test"
		if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,false,&comment);err==nil{t.Fatal("decision unexpectedly succeeded when audit insert failed")}
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1`,request.ID).Scan(&status);err!=nil{t.Fatalf("read rolled-back request: %v",err)}
		if status!="pending"{t.Fatalf("request status=%q after audit failure; want pending",status)}
		_,_=f.pool.Exec(f.ctx,fmt.Sprintf(`DROP TRIGGER IF EXISTS %s ON public.audit_events`,triggerName))
		_,_=f.pool.Exec(f.ctx,fmt.Sprintf(`DROP FUNCTION IF EXISTS public.%s()`,functionName))
	})

	t.Run("school scope blocks cross-school cancellation",func(t *testing.T){
		request:=f.request(t,f.staffPrincipalID,staffLeaveFixtureOffsetDate(55).Format("2006-01-02"),staffLeaveFixtureOffsetDate(55).Format("2006-01-02"))
		if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID+999999,request.ID);!errors.Is(err,ErrStaffLeaveAccessDenied){
			t.Fatalf("cross-school cancel error=%v, want access denied",err)
		}
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,request.ID,f.schoolID).Scan(&status);err!=nil{t.Fatalf("read cross-school request: %v",err)}
		if status!="pending"{t.Fatalf("cross-school operation changed request status to %q",status)}
	})
	t.Run("cancellation audit failure rolls back and successful cancellation is audited once",func(t *testing.T){
		request:=f.request(t,f.staffPrincipalID,staffLeaveFixtureOffsetDate(56).Format("2006-01-02"),staffLeaveFixtureOffsetDate(56).Format("2006-01-02"))
		if _,err:=f.pool.Exec(f.ctx,`CREATE OR REPLACE FUNCTION public.test_staff_leave_cancel_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $body$ BEGIN IF NEW.action='staff.leave.cancelled' THEN RAISE EXCEPTION 'forced cancellation audit failure'; END IF; RETURN NEW; END; $body$;`);err!=nil{t.Fatalf("create cancellation audit failure function: %v",err)}
		if _,err:=f.pool.Exec(f.ctx,`CREATE TRIGGER trg_test_staff_leave_cancel_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_leave_cancel_audit_failure()`);err!=nil{t.Fatalf("create cancellation audit failure trigger: %v",err)}
		t.Cleanup(func(){_,_=f.pool.Exec(context.Background(),`DROP TRIGGER IF EXISTS trg_test_staff_leave_cancel_audit_failure ON public.audit_events`);_,_=f.pool.Exec(context.Background(),`DROP FUNCTION IF EXISTS public.test_staff_leave_cancel_audit_failure()`)})
		if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,request.ID);err==nil{t.Fatal("cancellation unexpectedly succeeded when audit insert failed")}
		var status string
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,request.ID,f.schoolID).Scan(&status);err!=nil{t.Fatalf("read rolled-back cancellation: %v",err)}
		if status!="pending"{t.Fatalf("request status=%q after cancellation audit failure; want pending",status)}
		if _,err:=f.pool.Exec(f.ctx,`DROP TRIGGER IF EXISTS trg_test_staff_leave_cancel_audit_failure ON public.audit_events`);err!=nil{t.Fatalf("drop cancellation audit failure trigger: %v",err)}
		if _,err:=f.pool.Exec(f.ctx,`DROP FUNCTION IF EXISTS public.test_staff_leave_cancel_audit_failure()`);err!=nil{t.Fatalf("drop cancellation audit failure function: %v",err)}
		if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,request.ID);err!=nil{t.Fatalf("cancel leave request after removing forced failure: %v",err)}
		if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,request.ID,f.schoolID).Scan(&status);err!=nil{t.Fatalf("read cancelled request: %v",err)}
		if status!="cancelled"{t.Fatalf("request status=%q after cancellation; want cancelled",status)}
		var auditCount int
		if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.leave.cancelled' AND resource_id=$3`,f.schoolID,f.adminPrincipalID,fmt.Sprint(request.ID)).Scan(&auditCount);err!=nil{t.Fatalf("count cancellation audit: %v",err)}
		if auditCount!=1{t.Fatalf("cancellation audit count=%d want=1",auditCount)}
		if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,request.ID);!errors.Is(err,ErrStaffLeaveNotFound){t.Fatalf("second cancellation error=%v, want not found",err)}
	})
}

func TestStaffLeaveRequestValidationAndTargetEligibilityPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	firstHalf := "first_half"
	invalidSession := "evening"

	invalidRequests := []struct {
		name string
		item StaffLeaveRequest
	}{
		{
			name: "end date before start date",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,12), EndDate: staffLeaveFixtureDate(3,11),
				DurationType: "full_day", Reason: "Invalid date range",
			},
		},
		{
			name: "invalid calendar date",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: fmt.Sprintf("%04d-02-30", staffLeaveFixtureYear()), EndDate: staffLeaveFixtureDate(3,1),
				DurationType: "full_day", Reason: "Invalid calendar date",
			},
		},
		{
			name: "blank reason",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,13), EndDate: staffLeaveFixtureDate(3,13),
				DurationType: "full_day", Reason: "   ",
			},
		},
		{
			name: "unsupported duration",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,14), EndDate: staffLeaveFixtureDate(3,14),
				DurationType: "three_quarters", Reason: "Unsupported duration",
			},
		},
		{
			name: "half day without session",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,15), EndDate: staffLeaveFixtureDate(3,15),
				DurationType: "half_day", Reason: "Missing session",
			},
		},
		{
			name: "half day with invalid session",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,16), EndDate: staffLeaveFixtureDate(3,16),
				DurationType: "half_day", HalfDaySession: &invalidSession,
				Reason: "Invalid session",
			},
		},
		{
			name: "half day spanning multiple dates",
			item: StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: staffLeaveFixtureDate(3,17), EndDate: staffLeaveFixtureDate(3,18),
				DurationType: "half_day", HalfDaySession: &firstHalf,
				Reason: "Invalid half-day span",
			},
		},
	}

	for _, testCase := range invalidRequests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, testCase.item); !errors.Is(err, ErrInvalidStaffLeave) {
				t.Fatalf("CreateRequest error = %v, want ErrInvalidStaffLeave", err)
			}
		})
	}

	approved := f.request(t, f.staffPrincipalID, staffLeaveFixtureDate(4,10), staffLeaveFixtureDate(4,10))
	if err := f.repo.Decide(f.ctx, f.adminPrincipalID, f.schoolID, approved.ID, true, nil); err != nil {
		t.Fatalf("approve leave request for overlap check: %v", err)
	}
	if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
		StartDate: staffLeaveFixtureDate(4,10), EndDate: staffLeaveFixtureDate(4,11),
		DurationType: "full_day", Reason: "Overlaps approved leave",
	}); !errors.Is(err, ErrStaffLeaveConflict) {
		t.Fatalf("overlap with approved leave error = %v, want ErrStaffLeaveConflict", err)
	}

	cancelled := f.request(t, f.staffPrincipalID, staffLeaveFixtureDate(4,20), staffLeaveFixtureDate(4,20))
	if err := f.repo.Cancel(f.ctx, f.adminPrincipalID, f.schoolID, cancelled.ID); err != nil {
		t.Fatalf("cancel pending leave before reapplication: %v", err)
	}
	if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
		StartDate: staffLeaveFixtureDate(4,20), EndDate: staffLeaveFixtureDate(4,20),
		DurationType: "full_day", Reason: "Reapply after cancellation",
	}); err != nil {
		t.Fatalf("cancelled request should not block a new application: %v", err)
	}

	if item, err := f.repo.SaveType(f.ctx, f.adminPrincipalID, f.schoolID, f.leaveTypeID, StaffLeaveType{
		Name: "Inactive Integration Leave", IsPaid: true, RequiresApproval: true, IsActive: false,
	}); item != nil || !errors.Is(err, ErrStaffLeaveAccessDenied) {
		t.Fatalf("School Admin deactivation returned %+v, err=%v; want access denied", item, err)
	}
	if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
		StartDate: staffLeaveFixtureDate(5,1), EndDate: staffLeaveFixtureDate(5,1),
		DurationType: "full_day", Reason: "Canonical CL remains active",
	}); err != nil {
		t.Fatalf("active canonical leave type should remain available: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, "UPDATE staff_profiles SET employment_status='inactive' WHERE principal_id=$1 AND school_id=$2", f.staffPrincipalID, f.schoolID); err != nil {
		t.Fatalf("deactivate leave applicant profile: %v", err)
	}
	if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
		StartDate: staffLeaveFixtureDate(5,2), EndDate: staffLeaveFixtureDate(5,2),
		DurationType: "full_day", Reason: "Inactive staff member",
	}); !errors.Is(err, ErrStaffLeaveNotFound) {
		t.Fatalf("inactive staff request error = %v, want ErrStaffLeaveNotFound", err)
	}

	var foreignSchoolID, foreignStaffID int64
	suffix := fmt.Sprint(time.Now().UnixNano())
	if err := f.pool.QueryRow(f.ctx, "INSERT INTO schools (name,code,status) VALUES ($1,$2,'active') RETURNING id", "Leave Foreign School "+suffix, "LEAVE-FOR-"+suffix).Scan(&foreignSchoolID); err != nil {
		t.Fatalf("create foreign school fixture: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, "INSERT INTO users (school_id,username,password_hash,status) VALUES ($1,$2,'integration-password-hash','active') RETURNING principal_id", foreignSchoolID, "lf-"+suffix).Scan(&foreignStaffID); err != nil {
		t.Fatalf("create foreign staff account: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, "INSERT INTO staff_profiles (principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status) VALUES ($1,$2,$3,'Foreign Staff','Teacher','9876543212','active')", foreignStaffID, foreignSchoolID, "LF-"+suffix); err != nil {
		t.Fatalf("create foreign staff profile: %v", err)
	}
	if _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
		StaffPrincipalID: foreignStaffID, LeaveTypeID: f.leaveTypeID,
		StartDate: staffLeaveFixtureDate(5,3), EndDate: staffLeaveFixtureDate(5,3),
		DurationType: "full_day", Reason: "Foreign school target",
	}); !errors.Is(err, ErrStaffLeaveNotFound) {
		t.Fatalf("foreign-school staff request error = %v, want ErrStaffLeaveNotFound", err)
	}
}

func TestStaffLeaveDecisionRejectRequiresReasonAndPersistsAuditPostgresIntegration(t *testing.T) {
	f:=newStaffLeaveIntegrationFixture(t)
	request:=f.request(t,f.staffPrincipalID,staffLeaveFixtureOffsetDate(60).Format("2006-01-02"),staffLeaveFixtureOffsetDate(60).Format("2006-01-02"))
	if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,false,nil);!errors.Is(err,ErrInvalidStaffLeave){
		t.Fatalf("rejection without comment error=%v, want invalid leave",err)
	}
	comment:="Insufficient staffing"
	if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,false,&comment);err!=nil{t.Fatalf("reject leave with reason: %v",err)}
	var status,decisionComment string
	if err:=f.pool.QueryRow(f.ctx,`SELECT status,decision_comment FROM staff_leave_requests WHERE id=$1`,request.ID).Scan(&status,&decisionComment);err!=nil{t.Fatalf("read rejected leave: %v",err)}
	if status!="rejected"||decisionComment!=comment{t.Fatalf("rejected request status=%q comment=%q",status,decisionComment)}
	var auditCount int
	if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='staff.leave.rejected' AND resource_id=$3`,f.schoolID,f.adminPrincipalID,fmt.Sprint(request.ID)).Scan(&auditCount);err!=nil{t.Fatalf("count rejection audit: %v",err)}
	if auditCount!=1{t.Fatalf("rejection audit count=%d want=1",auditCount)}
	if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,request.ID,true,nil);!errors.Is(err,ErrStaffLeaveNotFound){
		t.Fatalf("second decision error=%v, want request not found",err)
	}
}


func TestStaffLeaveReportDateRangePostgresIntegration(t *testing.T) {
 f:=newStaffLeaveIntegrationFixture(t)
 beforeRange:=f.request(t,f.staffPrincipalID,staffLeaveFixtureDate(2,28),staffLeaveFixtureDate(3,2))
 inside:=f.request(t,f.staffPrincipalID,staffLeaveFixtureDate(3,10),staffLeaveFixtureDate(3,11))
 afterRange:=f.request(t,f.staffPrincipalID,staffLeaveFixtureDate(3,30),staffLeaveFixtureDate(4,2))
 outside:=f.request(t,f.staffPrincipalID,staffLeaveFixtureDate(4,10),staffLeaveFixtureDate(4,10))
 adminRequest:=f.request(t,f.adminPrincipalID,staffLeaveFixtureDate(3,20),staffLeaveFixtureDate(3,20))
 for _,item:=range []*StaffLeaveRequest{beforeRange,inside,afterRange,outside} {
  if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,item.ID,true,nil);err!=nil{t.Fatalf("approve leave request %d: %v",item.ID,err)}
 }
 got,err:=f.repo.ListRequests(f.ctx,f.adminPrincipalID,f.schoolID,"approved",0,"",staffLeaveFixtureDate(3,1),staffLeaveFixtureDate(3,31))
 if err!=nil{t.Fatalf("list approved leave overlapping March range: %v",err)}
 found:=map[int64]bool{}
 for _,item:=range got{found[item.ID]=true}
 if len(got)!=3||!found[beforeRange.ID]||!found[inside.ID]||!found[afterRange.ID]||found[outside.ID] {
  t.Fatalf("range returned %+v; want requests %d, %d and %d, excluding %d",got,beforeRange.ID,inside.ID,afterRange.ID,outside.ID)
 }

 onDate,err:=f.repo.ListRequests(f.ctx,f.adminPrincipalID,f.schoolID,"approved",0,staffLeaveFixtureDate(3,1),"","")
 if err!=nil{t.Fatalf("list approved leave on March 1: %v",err)}
 if len(onDate)!=1||onDate[0].ID!=beforeRange.ID {
  t.Fatalf("single-date filter returned %+v; want only overlapping request %d",onDate,beforeRange.ID)
 }

 byStaff,err:=f.repo.ListRequests(f.ctx,f.adminPrincipalID,f.schoolID,"pending",f.adminPrincipalID,"","","")
 if err!=nil{t.Fatalf("list pending leave for one staff member: %v",err)}
 if len(byStaff)!=1||byStaff[0].ID!=adminRequest.ID {
  t.Fatalf("staff filter returned %+v; want only request %d",byStaff,adminRequest.ID)
 }

 invalidFilters := []struct {
  name, onDate, fromDate, toDate string
 }{
  {name: "partial range", fromDate: staffLeaveFixtureDate(3,1)},
  {name: "reversed range", fromDate: staffLeaveFixtureDate(3,31), toDate: staffLeaveFixtureDate(3,1)},
  {name: "invalid calendar date", onDate: fmt.Sprintf("%04d-02-30", staffLeaveFixtureYear())},
  {name: "non-canonical date", onDate: fmt.Sprintf("%d-3-1", staffLeaveFixtureYear())"},
 }
 for _, testCase := range invalidFilters {
  t.Run("rejects "+testCase.name+" leave list filter", func(t *testing.T) {
   if _, err := f.repo.ListRequests(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, testCase.onDate, testCase.fromDate, testCase.toDate); !errors.Is(err, ErrInvalidStaffLeave) {
    t.Fatalf("invalid filter error=%v; want ErrInvalidStaffLeave", err)
   }
  })
 }
 if _, err := f.repo.ListRequests(f.ctx, f.staffPrincipalID, f.schoolID, "", 0, fmt.Sprintf("%04d-02-30", staffLeaveFixtureYear()), "", ""); !errors.Is(err, ErrStaffLeaveAccessDenied) {
  t.Fatalf("unauthorized invalid leave-list filter error=%v; want access denied before validation", err)
 }

 crossSchool,err:=f.repo.ListRequests(f.ctx,f.adminPrincipalID,f.schoolID+999999,"",0,"","","")
 if !errors.Is(err,ErrStaffLeaveAccessDenied) {
  t.Fatalf("cross-school leave list error=%v; want access denied",err)
 }
 if len(crossSchool)!=0 {
  t.Fatalf("cross-school leave list returned records: %+v",crossSchool)
 }
}

func TestSchoolHolidayInactiveListingRequiresManagePermissionPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: f.academicYearID,
		HolidayDate: staffLeaveFixtureDate(1,10), Name: "Active integration holiday", IsActive: true,
	}); err != nil {
		t.Fatalf("create active holiday: %v", err)
	}
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,11), Name: "Inactive integration holiday", IsActive: true,
	}); err != nil {
		t.Fatalf("create holiday to deactivate: %v", err)
	}
	var inactiveID int64
	if err := f.pool.QueryRow(f.ctx, `SELECT id FROM school_holidays WHERE school_id=$1 AND name='Inactive integration holiday'`, f.schoolID).Scan(&inactiveID); err != nil {
		t.Fatalf("load holiday to deactivate: %v", err)
	}
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, inactiveID, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,11), Name: "Inactive integration holiday", IsActive: false,
	}); err != nil {
		t.Fatalf("deactivate holiday: %v", err)
	}

	activeOnly, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(1,1), staffLeaveFixtureDate(1,31), false)
	if err != nil {
		t.Fatalf("list active holidays: %v", err)
	}
	if len(activeOnly) != 1 || !activeOnly[0].IsActive {
		t.Fatalf("active-only list = %+v; want only the active holiday", activeOnly)
	}

	all, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(1,1), staffLeaveFixtureDate(1,31), true)
	if err != nil {
		t.Fatalf("list all holidays as manager: %v", err)
	}
	if len(all) != 2 {
		t.Fatalf("manager holiday list count=%d; want active and inactive entries", len(all))
	}
	var foundInactive bool
	for _, item := range all {
		if item.Name == "Inactive integration holiday" && !item.IsActive {
			foundInactive = true
		}
	}
	if !foundInactive {
		t.Fatalf("manager holiday list did not include inactive entry: %+v", all)
	}

	if _, err := f.repo.ListHolidays(f.ctx, f.staffPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(1,1), staffLeaveFixtureDate(1,31), true); !errors.Is(err, ErrStaffLeaveAccessDenied) {
		t.Fatalf("non-manager inactive holiday listing error=%v; want access denied", err)
	}
}

func TestSchoolHolidayDuplicateAndConflictingUpdatePostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)

	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: f.academicYearID, HolidayDate: fmt.Sprintf("%04d-01-01", staffLeaveFixtureYear()-1), Name: "Outside Academic Year", IsActive: true,
	}); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("holiday outside selected Academic Year error=%v; want ErrInvalidStaffLeave", err)
	}
	first, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,26), Name: "Republic Day", IsActive: true,
	})
	if err != nil {
		t.Fatalf("create first holiday: %v", err)
	}

	// The same school/date/name is a duplicate even when the name casing or
	// surrounding whitespace differs.
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,26), Name: "  republic day  ", IsActive: true,
	}); !errors.Is(err, ErrStaffLeaveConflict) {
		t.Fatalf("case-insensitive duplicate holiday error=%v; want conflict", err)
	}

	second, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,27), Name: "School Foundation Day", IsActive: true,
	})
	if err != nil {
		t.Fatalf("create second holiday: %v", err)
	}

	// Updating another row into the first row's unique key must fail without
	// changing the existing row or writing a success audit event.
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, second.ID, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(1,26), Name: "REPUBLIC DAY", IsActive: true,
	}); !errors.Is(err, ErrStaffLeaveConflict) {
		t.Fatalf("conflicting holiday update error=%v; want conflict", err)
	}

	var date, name string
	if err := f.pool.QueryRow(f.ctx, `SELECT holiday_date::text,name FROM school_holidays WHERE id=$1 AND school_id=$2`, second.ID, f.schoolID).Scan(&date, &name); err != nil {
		t.Fatalf("read second holiday after conflicting update: %v", err)
	}
	if date != staffLeaveFixtureDate(1,27) || name != "School Foundation Day" {
		t.Fatalf("conflicting update changed second holiday to %s %q", date, name)
	}

	var firstAuditCount, secondAuditCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.holiday.created' AND resource_id=$3`, f.schoolID, f.adminPrincipalID, fmt.Sprint(first.ID)).Scan(&firstAuditCount); err != nil {
		t.Fatalf("count first holiday audit: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='school_holiday' AND resource_id=$3`, f.schoolID, f.adminPrincipalID, fmt.Sprint(second.ID)).Scan(&secondAuditCount); err != nil {
		t.Fatalf("count second holiday audit: %v", err)
	}
	if firstAuditCount != 1 || secondAuditCount != 1 {
		t.Fatalf("holiday audit counts first=%d second=%d; want exactly one successful create audit per row", firstAuditCount, secondAuditCount)
	}
}

func TestSchoolHolidayCrossSchoolWriteAndAuditRollbackPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)

	updateTarget,err:=f.repo.SaveHoliday(f.ctx,f.adminPrincipalID,f.schoolID,0,SchoolHoliday{AcademicYearID: f.academicYearID, HolidayDate:staffLeaveFixtureDate(8,16),Name:"Audit rollback update target",IsActive:true})
	if err!=nil{t.Fatalf("create holiday update target: %v",err)}
	var updateAuditBefore int
	if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='school_holiday' AND resource_id=$3`,f.schoolID,f.adminPrincipalID,fmt.Sprint(updateTarget.ID)).Scan(&updateAuditBefore);err!=nil{t.Fatalf("count holiday update audit before failure: %v",err)}

	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID+999999, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(8,15), Name: "Cross-school holiday", IsActive: true,
	}); !errors.Is(err, ErrStaffLeaveAccessDenied) {
		t.Fatalf("cross-school holiday create error=%v; want access denied", err)
	}

	const functionName = "test_school_holiday_audit_failure"
	const triggerName = "trg_test_school_holiday_audit_failure"
	if _, err := f.pool.Exec(f.ctx, `CREATE OR REPLACE FUNCTION public.test_school_holiday_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN IF NEW.action IN ('school.holiday.created','school.holiday.updated') THEN RAISE EXCEPTION 'forced holiday audit failure'; END IF; RETURN NEW; END $$`); err != nil {
		t.Fatalf("create holiday audit failure function: %v", err)
	}
	if _, err := f.pool.Exec(f.ctx, `CREATE TRIGGER trg_test_school_holiday_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_school_holiday_audit_failure()`); err != nil {
		t.Fatalf("create holiday audit failure trigger: %v", err)
	}
	t.Cleanup(func() {
		_, _ = f.pool.Exec(context.Background(), `DROP TRIGGER IF EXISTS trg_test_school_holiday_audit_failure ON public.audit_events`)
		_, _ = f.pool.Exec(context.Background(), `DROP FUNCTION IF EXISTS public.test_school_holiday_audit_failure()`)
	})

	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{AcademicYearID: f.academicYearID, 
		HolidayDate: staffLeaveFixtureDate(8,15), Name: "Audit rollback holiday", IsActive: true,
	}); err == nil {
		t.Fatal("holiday create unexpectedly succeeded when audit insert failed")
	}

	if _,err:=f.repo.SaveHoliday(f.ctx,f.adminPrincipalID,f.schoolID,updateTarget.ID,SchoolHoliday{AcademicYearID: f.academicYearID, HolidayDate:staffLeaveFixtureDate(8,17),Name:"Should Not Persist",IsActive:false});err==nil{t.Fatal("holiday update unexpectedly succeeded when audit insert failed")}
	var currentDate,currentName string
	if err:=f.pool.QueryRow(f.ctx,`SELECT holiday_date::text,name FROM school_holidays WHERE id=$1 AND school_id=$2`,updateTarget.ID,f.schoolID).Scan(&currentDate,&currentName);err!=nil{t.Fatalf("read holiday after update audit failure: %v",err)}
	var updateAuditAfter int
	if err:=f.pool.QueryRow(f.ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_type='school_holiday' AND resource_id=$3`,f.schoolID,f.adminPrincipalID,fmt.Sprint(updateTarget.ID)).Scan(&updateAuditAfter);err!=nil{t.Fatalf("count holiday update audit after failure: %v",err)}
	if currentDate!=staffLeaveFixtureDate(8,16)||currentName!="Audit rollback update target"||updateAuditAfter!=updateAuditBefore{t.Fatalf("holiday update audit failure left partial state: date=%q name=%q audits before=%d after=%d",currentDate,currentName,updateAuditBefore,updateAuditAfter)}

	var holidayCount, auditCount int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM school_holidays WHERE school_id=$1 AND name='Audit rollback holiday'`, f.schoolID).Scan(&holidayCount); err != nil {
		t.Fatalf("count holiday rows after audit failure: %v", err)
	}
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND action='school.holiday.created' AND metadata->>'holiday_date'=$3`, f.schoolID, f.adminPrincipalID, staffLeaveFixtureDate(8,15)).Scan(&auditCount); err != nil {
		t.Fatalf("count holiday audit rows after audit failure: %v", err)
	}
	if holidayCount != 0 || auditCount != 0 {
		t.Fatalf("audit failure left partial state: holiday rows=%d audit rows=%d; want both zero", holidayCount, auditCount)
	}
}

func TestSchoolHolidaySupportsInclusiveMultiDayRangesPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	item, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: f.academicYearID,
		HolidayDate: staffLeaveFixtureDate(5,20),
		StartDate: staffLeaveFixtureDate(5,20),
		EndDate: staffLeaveFixtureDate(6,25),
		Name: "Summer Vacation",
		IsActive: true,
	})
	if err != nil { t.Fatalf("create multi-day summer vacation: %v", err) }
	if item.StartDate != staffLeaveFixtureDate(5,20) || item.EndDate != staffLeaveFixtureDate(6,25) || item.HolidayDate != item.StartDate {
		t.Fatalf("saved range = %+v; want inclusive May 20 through June 25", item)
	}
	inside, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(6,10), staffLeaveFixtureDate(6,12), false)
	if err != nil { t.Fatalf("list a date window inside holiday range: %v", err) }
	if len(inside) != 1 || inside[0].ID != item.ID || inside[0].StartDate != staffLeaveFixtureDate(5,20) || inside[0].EndDate != staffLeaveFixtureDate(6,25) {
		t.Fatalf("overlapping date-window list = %+v; want the complete matching range", inside)
	}
	after, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(6,26), staffLeaveFixtureDate(6,30), false)
	if err != nil { t.Fatalf("list dates after holiday range: %v", err) }
	if len(after) != 0 { t.Fatalf("dates after holiday end returned holidays: %+v", after) }
	var otherAcademicYearID int64
	otherYear := staffLeaveFixtureYear() + 1
	otherYearStart := fmt.Sprintf("%04d-11-01", otherYear)
	otherYearEnd := fmt.Sprintf("%04d-10-31", otherYear+1)
	if err := f.pool.QueryRow(f.ctx, `
		INSERT INTO academic_years(school_id,name,starts_on,ends_on,status,is_current)
		VALUES($1,$2,$3::date,$4::date,'planned',FALSE) RETURNING id
	`, f.schoolID, fmt.Sprintf("Other holiday AY %d", time.Now().UnixNano()), otherYearStart, otherYearEnd).Scan(&otherAcademicYearID); err != nil {
		t.Fatalf("create second Academic Year for identity-scope check: %v", err)
	}
	wrongYear, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, otherAcademicYearID, staffLeaveFixtureDate(6,10), staffLeaveFixtureDate(6,12), false)
	if err != nil { t.Fatalf("list same dates under another Academic Year: %v", err) }
	if len(wrongYear) != 0 { t.Fatalf("holiday leaked into another Academic Year: %+v", wrongYear) }
	winter, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: otherAcademicYearID,
		HolidayDate: fmt.Sprintf("%04d-12-20", otherYear), StartDate: fmt.Sprintf("%04d-12-20", otherYear), EndDate: fmt.Sprintf("%04d-01-05", otherYear+1),
		Name: "Winter Vacation", IsActive: true,
	})
	if err != nil { t.Fatalf("create winter vacation across December/January: %v", err) }
	winterWindow, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, otherAcademicYearID, fmt.Sprintf("%04d-12-31", otherYear), fmt.Sprintf("%04d-01-02", otherYear+1), false)
	if err != nil { t.Fatalf("list date window inside winter vacation: %v", err) }
	if len(winterWindow) != 1 || winterWindow[0].ID != winter.ID {
		t.Fatalf("cross-year winter vacation was not returned for its AY: %+v", winterWindow)
	}
	if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: f.academicYearID, HolidayDate: staffLeaveFixtureDate(12,20), StartDate: staffLeaveFixtureDate(12,20),
		EndDate: fmt.Sprintf("%04d-01-05", staffLeaveFixtureYear()+1), Name: "Outside Academic Year Range", IsActive: true,
	}); !errors.Is(err, ErrInvalidStaffLeave) {
		t.Fatalf("range extending beyond selected Academic Year error=%v; want ErrInvalidStaffLeave", err)
	}
}

func TestStaffLeaveDecisionAndCancellationRaceHasOneAuditedWinnerPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	day := staffLeaveFixtureOffsetDate(70).Format("2006-01-02")
	request := f.request(t, f.staffPrincipalID, day, day)

	start := make(chan struct{})
	results := make(chan error, 2)
	go func() {
		<-start
		results <- f.repo.Decide(f.ctx, f.adminPrincipalID, f.schoolID, request.ID, true, nil)
	}()
	go func() {
		<-start
		results <- f.repo.Cancel(f.ctx, f.adminPrincipalID, f.schoolID, request.ID)
	}()
	close(start)

	successes, losers := 0, 0
	for i := 0; i < 2; i++ {
		err := <-results
		switch {
		case err == nil:
			successes++
		case errors.Is(err, ErrStaffLeaveNotFound), errors.Is(err, ErrInvalidStaffLeave):
			// The losing cancellation may observe the approved state either
			// before it starts waiting (missing reason is invalid for approved
			// leave) or after it observed pending and waited behind approval
			// (stale pending intent is not found). Neither may add a transition.
			losers++
		default:
			t.Fatalf("unexpected decision/cancellation race error: %v", err)
		}
	}
	if successes != 1 || losers != 1 {
		t.Fatalf("race outcomes successes=%d losers=%d; want one winner and one loser", successes, losers)
	}

	var status string
	if err := f.pool.QueryRow(f.ctx, `SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, request.ID, f.schoolID).Scan(&status); err != nil {
		t.Fatalf("read final leave request status: %v", err)
	}
	if status != "approved" && status != "cancelled" {
		t.Fatalf("final status=%q want approved or cancelled", status)
	}

	var decisionAudits, cancellationAudits int
	if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FILTER (WHERE action='staff.leave.approved'), COUNT(*) FILTER (WHERE action='staff.leave.cancelled') FROM audit_events WHERE school_id=$1 AND resource_type='staff_leave_request' AND resource_id=$2`, f.schoolID, fmt.Sprint(request.ID)).Scan(&decisionAudits, &cancellationAudits); err != nil {
		t.Fatalf("count competing leave transition audits: %v", err)
	}
	if decisionAudits+cancellationAudits != 1 {
		t.Fatalf("decision audits=%d cancellation audits=%d; want exactly one committed transition audit", decisionAudits, cancellationAudits)
	}
	if status == "approved" && (decisionAudits != 1 || cancellationAudits != 0) {
		t.Fatalf("approved request has inconsistent audit counts: decision=%d cancellation=%d", decisionAudits, cancellationAudits)
	}
	if status == "cancelled" && (decisionAudits != 0 || cancellationAudits != 1) {
		t.Fatalf("cancelled request has inconsistent audit counts: decision=%d cancellation=%d", decisionAudits, cancellationAudits)
	}
}


func TestStaffLeaveRequestPaginationPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	base := staffLeaveFixtureOffsetDate(90)
	for i := 0; i < 5; i++ {
		start := base.AddDate(0, 0, i*2).Format("2006-01-02")
		f.request(t, f.staffPrincipalID, start, start)
	}

	first, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "", 0, 1, 2)
	if err != nil {
		t.Fatalf("read first leave request page: %v", err)
	}
	if first.Total != 5 || len(first.Items) != 2 {
		t.Fatalf("first page total=%d rows=%d; want total=5 rows=2", first.Total, len(first.Items))
	}
	if first.Items[0].CreatedAt.Before(first.Items[1].CreatedAt) ||
		(first.Items[0].CreatedAt.Equal(first.Items[1].CreatedAt) && first.Items[0].ID <= first.Items[1].ID) {
		t.Fatalf("leave page ordering is not newest-submission-first: created_at=%s id=%d then created_at=%s id=%d", first.Items[0].CreatedAt, first.Items[0].ID, first.Items[1].CreatedAt, first.Items[1].ID)
	}

	second, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "pending", f.staffPrincipalID, "", "", "", "", 0, 2, 2)
	if err != nil {
		t.Fatalf("read filtered second leave request page: %v", err)
	}
	if second.Total != 5 || len(second.Items) != 2 {
		t.Fatalf("filtered second page total=%d rows=%d; want total=5 rows=2", second.Total, len(second.Items))
	}
	third, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "", 0, 3, 2)
	if err != nil {
		t.Fatalf("read final leave request page: %v", err)
	}
	if third.Total != 5 || len(third.Items) != 1 {
		t.Fatalf("final page total=%d rows=%d; want total=5 rows=1", third.Total, len(third.Items))
	}
	empty, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "", 0, 4, 2)
	if err != nil {
		t.Fatalf("read out-of-range leave request page: %v", err)
	}
	if empty.Total != 5 || len(empty.Items) != 0 {
		t.Fatalf("out-of-range page total=%d rows=%d; want total=5 rows=0", empty.Total, len(empty.Items))
	}

	targetDate := third.Items[0].StartDate
	byDate, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", f.staffPrincipalID, targetDate, "", "", "", 0, 1, 10)
	if err != nil {
		t.Fatalf("read leave request single-date filter: %v", err)
	}
	if byDate.Total != 1 || len(byDate.Items) != 1 || byDate.Items[0].StartDate != targetDate {
		t.Fatalf("single-date filter total=%d rows=%d; want exactly the matching request", byDate.Total, len(byDate.Items))
	}

	rangeFrom := base.AddDate(0, 0, 2).Format("2006-01-02")
	rangeTo := base.AddDate(0, 0, 4).Format("2006-01-02")
	byRange, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", f.staffPrincipalID, "", rangeFrom, rangeTo, "", 0, 1, 10)
	if err != nil { t.Fatalf("read leave request overlapping date-range filter: %v", err) }
	if byRange.Total != 2 || len(byRange.Items) != 2 {
		t.Fatalf("date-range filter total=%d rows=%d; want exactly two overlapping requests", byRange.Total, len(byRange.Items))
	}

	bySearch, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "Leave Applicant", 0, 1, 10)
	if err != nil { t.Fatalf("read leave request text search: %v", err) }
	if bySearch.Total != 5 || len(bySearch.Items) != 5 {
		t.Fatalf("text search total=%d rows=%d; want all five requests for Leave Applicant", bySearch.Total, len(bySearch.Items))
	}
	byType, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "", f.leaveTypeID, 1, 10)
	if err != nil { t.Fatalf("read leave type filter: %v", err) }
	if byType.Total != 5 || len(byType.Items) != 5 {
		t.Fatalf("leave type filter total=%d rows=%d; want all five matching requests", byType.Total, len(byType.Items))
	}
	noMatch, err := f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID, "", 0, "", "", "", "no-such-employee", f.leaveTypeID, 1, 10)
	if err != nil { t.Fatalf("read combined leave request filters: %v", err) }
	if noMatch.Total != 0 || len(noMatch.Items) != 0 {
		t.Fatalf("combined filter total=%d rows=%d; want no matches", noMatch.Total, len(noMatch.Items))
	}

	_, err = f.repo.ListRequestsPage(f.ctx, f.adminPrincipalID, f.schoolID+999999, "", 0, "", "", "", "", 0, 1, 2)
	if !errors.Is(err, ErrStaffLeaveAccessDenied) {
		t.Fatalf("cross-school pagination error=%v, want access denied", err)
	}
}

func TestStaffLeaveRequestSerializesWithEmploymentInactivationPostgresIntegration(t *testing.T) {
    f := newStaffLeaveIntegrationFixture(t)
    day := staffLeaveFixtureOffsetDate(120).Format("2006-01-02")
    inactivationTx, err := f.pool.Begin(f.ctx)
    if err != nil { t.Fatalf("begin employment inactivation: %v", err) }
    defer func() { _ = inactivationTx.Rollback(context.Background()) }()
    if _, err := inactivationTx.Exec(f.ctx, `UPDATE staff_profiles SET employment_status='inactive',updated_at=NOW() WHERE principal_id=$1 AND school_id=$2`, f.staffPrincipalID, f.schoolID); err != nil {
        t.Fatalf("lock and inactivate leave applicant: %v", err)
    }
    result := make(chan error, 1)
    started := make(chan struct{})
    go func() {
        close(started)
        _, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
            StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
            StartDate: day, EndDate: day, DurationType: "full_day", Reason: "Inactivation race test",
        })
        result <- err
    }()
    <-started
    select {
    case err := <-result:
        t.Fatalf("leave request completed while employment inactivation held the profile row: %v", err)
    case <-time.After(150 * time.Millisecond):
    }
    if err := inactivationTx.Commit(f.ctx); err != nil { t.Fatalf("commit employment inactivation: %v", err) }
    select {
    case err := <-result:
        if !errors.Is(err, ErrStaffLeaveNotFound) { t.Fatalf("leave request after inactivation error=%v; want not found", err) }
    case <-time.After(5 * time.Second):
        t.Fatal("leave request did not finish after inactivation committed")
    }
    var requests int
    if err := f.pool.QueryRow(f.ctx, `SELECT COUNT(*) FROM staff_leave_requests WHERE school_id=$1 AND staff_principal_id=$2 AND start_date=$3::date`, f.schoolID, f.staffPrincipalID, day).Scan(&requests); err != nil { t.Fatalf("count leave requests after inactivation: %v", err) }
    if requests != 0 { t.Fatalf("leave requests for inactive employee=%d; want 0", requests) }
}

func TestStaffLeaveRequestRejectsDatesAfterEmploymentEndDatePostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)
	finalWorkingDate := time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := f.pool.Exec(f.ctx, `
		UPDATE staff_profiles
		   SET employment_end_date=$3::date, employment_end_reason='terminated'
		 WHERE school_id=$1 AND principal_id=$2
	`, f.schoolID, f.staffPrincipalID, finalWorkingDate.Format("2006-01-02")); err != nil {
		t.Fatalf("set employee final working date: %v", err)
	}
	afterFinalDate := finalWorkingDate.AddDate(0, 0, 1).Format("2006-01-02")
	cases := []struct { name, start, end string }{
		{name: "request starts after final working date", start: afterFinalDate, end: afterFinalDate},
		{name: "request range extends beyond final working date", start: finalWorkingDate.Format("2006-01-02"), end: afterFinalDate},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := f.repo.CreateRequest(f.ctx, f.adminPrincipalID, f.schoolID, StaffLeaveRequest{
				StaffPrincipalID: f.staffPrincipalID, LeaveTypeID: f.leaveTypeID,
				StartDate: tc.start, EndDate: tc.end, DurationType: "full_day", Reason: "Employment end boundary test",
			})
			if !errors.Is(err, ErrStaffAttendanceAfterEmploymentEndDate) {
				t.Fatalf("CreateRequest error=%v; want ErrStaffAttendanceAfterEmploymentEndDate", err)
			}
		})
	}
	var requests int
	if err := f.pool.QueryRow(f.ctx, `
		SELECT COUNT(*) FROM staff_leave_requests
		 WHERE school_id=$1 AND staff_principal_id=$2
		   AND start_date >= $3::date
	`, f.schoolID, f.staffPrincipalID, finalWorkingDate.Format("2006-01-02")).Scan(&requests); err != nil {
		t.Fatalf("count leave requests after rejected employment-end writes: %v", err)
	}
	if requests != 0 { t.Fatalf("leave requests after rejected employment-end writes=%d; want 0", requests) }
}


func TestSchoolHolidayCategoryPersistsAndRejectsUnknownValuesPostgresIntegration(t *testing.T) {
	f := newStaffLeaveIntegrationFixture(t)

	created, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
		AcademicYearID: f.academicYearID,
		StartDate:      staffLeaveFixtureDate(1,10),
		EndDate:        staffLeaveFixtureDate(1,10),
		Name:           "Summer Vacation",
		Category:       "vacation_break",
		IsActive:       true,
	})
	if err != nil {
		t.Fatalf("create categorized holiday: %v", err)
	}
	if created.Category != "vacation_break" {
		t.Fatalf("created category = %q; want vacation_break", created.Category)
	}

	items, err := f.repo.ListHolidays(f.ctx, f.adminPrincipalID, f.schoolID, f.academicYearID, staffLeaveFixtureDate(1,1), staffLeaveFixtureDate(1,31), false)
	if err != nil {
		t.Fatalf("list categorized holiday: %v", err)
	}
	if len(items) != 1 || items[0].Category != "vacation_break" {
		t.Fatalf("listed holidays = %+v; want one vacation_break holiday", items)
	}

	for _, invalidCategory := range []string{"unapproved_category", "summer_vacation", "winter_vacation", "autumn_midterm_break"} {
		if _, err := f.repo.SaveHoliday(f.ctx, f.adminPrincipalID, f.schoolID, 0, SchoolHoliday{
			AcademicYearID: f.academicYearID,
			StartDate:      staffLeaveFixtureDate(1,11),
			EndDate:        staffLeaveFixtureDate(1,11),
			Name:           "Invalid category holiday",
			Category:       invalidCategory,
			IsActive:       true,
		}); !errors.Is(err, ErrInvalidStaffLeave) {
			t.Fatalf("invalid category %q error = %v; want ErrInvalidStaffLeave", invalidCategory, err)
		}
	}
}


func TestAttendanceWritesCannotOverrideApprovedLeavePostgresIntegration(t *testing.T) {
    f := newStaffLeaveIntegrationFixture(t)
    today := schooltime.TodayDate()
    request := f.request(t, f.staffPrincipalID, today, today)
    if err := f.repo.Decide(f.ctx, f.adminPrincipalID, f.schoolID, request.ID, true, nil); err != nil {
        t.Fatalf("approve same-day leave: %v", err)
    }

    attendanceRepo := NewStaffAttendanceRepository(f.pool)
    day, err := time.Parse("2006-01-02", today)
    if err != nil { t.Fatal(err) }

    if _, err := attendanceRepo.Mark(f.ctx, f.adminPrincipalID, f.schoolID, f.staffPrincipalID, day, "absent", nil); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) {
        t.Fatalf("individual mark error=%v; want approved-leave conflict", err)
    }
    if created, err := attendanceRepo.MarkBulk(f.ctx, f.adminPrincipalID, f.schoolID, []int64{f.staffPrincipalID}, day, "present", nil); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) || created != 0 {
        t.Fatalf("bulk mark created=%d error=%v; want 0 and approved-leave conflict", created, err)
    }
    if created, err := attendanceRepo.MarkBulkMixed(f.ctx, f.adminPrincipalID, f.schoolID, []StaffAttendanceBulkEntry{{StaffPrincipalID:f.staffPrincipalID, Status:"present"}}, day); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) || created != 0 {
        t.Fatalf("mixed bulk mark created=%d error=%v; want 0 and approved-leave conflict", created, err)
    }

    var attendanceID int64
    if err := f.pool.QueryRow(f.ctx, `SELECT id FROM staff_attendance_records WHERE school_id=$1 AND staff_principal_id=$2 AND attendance_date=$3::date AND leave_request_id=$4`, f.schoolID, f.staffPrincipalID, today, request.ID).Scan(&attendanceID); err != nil {
        t.Fatalf("load approved leave attendance projection: %v", err)
    }
    if _, err := attendanceRepo.Update(f.ctx, f.adminPrincipalID, f.schoolID, attendanceID, "absent", nil); !errors.Is(err, ErrStaffAttendanceApprovedLeaveConflict) {
        t.Fatalf("update linked approved leave projection error=%v; want approved-leave conflict", err)
    }

    var status string
    if err := f.pool.QueryRow(f.ctx, `SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`, request.ID, f.schoolID).Scan(&status); err != nil {
        t.Fatalf("read approved leave after blocked attendance writes: %v", err)
    }
    if status != "approved" { t.Fatalf("leave status=%q after blocked attendance writes; want approved", status) }
}


func TestApprovedStaffLeavePartialAndFullCancellationPostgresIntegration(t *testing.T) {
 f:=newStaffLeaveIntegrationFixture(t)
 today,err:=time.Parse("2006-01-02",schooltime.TodayDate())
 if err!=nil{t.Fatalf("parse school today: %v",err)}
 date:=func(offset int)string{return today.AddDate(0,0,offset).Format("2006-01-02")}
 createApproved:=func(t *testing.T,staffID int64,start,end,reason string)int64{
  t.Helper()
  var systemTypeID int64
  if err:=f.pool.QueryRow(f.ctx,`SELECT system_leave_type_id FROM staff_leave_types WHERE id=$1 AND school_id=$2`,f.leaveTypeID,f.schoolID).Scan(&systemTypeID);err!=nil{t.Fatalf("load canonical leave type: %v",err)}
  var id int64
  if err:=f.pool.QueryRow(f.ctx,`INSERT INTO staff_leave_requests
    (school_id,staff_principal_id,leave_type_id,system_leave_type_id,start_date,end_date,duration_type,reason,status,created_by_principal_id)
    VALUES($1,$2,$3,$4,$5::date,$6::date,'full_day',$7,'pending',$8) RETURNING id`,
    f.schoolID,staffID,f.leaveTypeID,systemTypeID,start,end,reason,f.adminPrincipalID).Scan(&id);err!=nil{t.Fatalf("insert historical leave request fixture: %v",err)}
  if err:=f.repo.Decide(f.ctx,f.adminPrincipalID,f.schoolID,id,true,nil);err!=nil{t.Fatalf("approve leave request %d: %v",id,err)}
  return id
 }

 t.Run("partial cancellation preserves past dates and removes only current future projections",func(t *testing.T){
  start,end:=date(-2),date(2)
  id:=createApproved(t,f.staffPrincipalID,start,end,"Partial cancellation integration")
  var before int
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2`,f.schoolID,id).Scan(&before);err!=nil{t.Fatalf("count initial leave projections: %v",err)}
  if before!=5{t.Fatalf("initial projection count=%d want=5",before)}
  if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,id);!errors.Is(err,ErrInvalidStaffLeave){t.Fatalf("approved leave cancellation without reason error=%v, want ErrInvalidStaffLeave",err)}
  if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,id,"School schedule changed");err!=nil{t.Fatalf("partially cancel approved leave: %v",err)}

  var status,storedStart,storedEnd,effectiveEnd,cancelStart,cancelEnd,reason string
  var cancelledBy int64
  var cancelledAt *time.Time
  if err:=f.pool.QueryRow(f.ctx,`SELECT status,start_date::text,end_date::text,effective_end_date::text,
    cancelled_start_date::text,cancelled_end_date::text,cancellation_reason,cancelled_by_principal_id,cancelled_at
    FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,id,f.schoolID).Scan(
    &status,&storedStart,&storedEnd,&effectiveEnd,&cancelStart,&cancelEnd,&reason,&cancelledBy,&cancelledAt);err!=nil{t.Fatalf("read partially cancelled request: %v",err)}
  if status!="approved"||storedStart!=start||storedEnd!=end||effectiveEnd!=date(-1)||cancelStart!=date(0)||cancelEnd!=end||reason!="School schedule changed"||cancelledBy!=f.adminPrincipalID||cancelledAt==nil{
   t.Fatalf("partial cancellation state status=%q original=%s..%s effective_end=%s cancelled=%s..%s reason=%q actor=%d at=%v",status,storedStart,storedEnd,effectiveEnd,cancelStart,cancelEnd,reason,cancelledBy,cancelledAt)
  }
  var pastRows,cancelledRows int
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FILTER (WHERE attendance_date < $3::date),count(*) FILTER (WHERE attendance_date >= $3::date)
    FROM staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2`,f.schoolID,id,date(0)).Scan(&pastRows,&cancelledRows);err!=nil{t.Fatalf("count projections after partial cancellation: %v",err)}
  if pastRows!=2||cancelledRows!=0{t.Fatalf("projections after partial cancellation past=%d cancelled=%d; want 2 and 0",pastRows,cancelledRows)}

  page,err:=f.repo.ListRequestsPage(f.ctx,f.adminPrincipalID,f.schoolID,"partially_cancelled",0,"","","","",0,1,10)
  if err!=nil{t.Fatalf("list partially cancelled request: %v",err)}
  if page.Total!=1||len(page.Items)!=1||page.Items[0].Status!="partially_cancelled"||page.Items[0].EffectiveEndDate!=date(-1)||page.Items[0].CancelledStartDate==nil||*page.Items[0].CancelledStartDate!=date(0){
   t.Fatalf("partial cancellation page=%+v",page)
  }

  tx,err:=f.pool.Begin(f.ctx);if err!=nil{t.Fatalf("begin attendance eligibility check: %v",err)}
  if err:=ensureNoApprovedStaffLeave(f.ctx,tx,f.schoolID,f.staffPrincipalID,today);err!=nil{t.Fatalf("cancelled current date should be available for attendance: %v",err)}
  if err:=ensureNoApprovedStaffLeave(f.ctx,tx,f.schoolID,f.staffPrincipalID,today.AddDate(0,0,-1));!errors.Is(err,ErrStaffAttendanceApprovedLeaveConflict){t.Fatalf("past approved leave date conflict=%v, want approved-leave conflict",err)}
  _=tx.Rollback(f.ctx)
  attendanceRepo:=NewStaffAttendanceRepository(f.pool)
  if _,err:=attendanceRepo.Mark(f.ctx,f.adminPrincipalID,f.schoolID,f.staffPrincipalID,today,"present",nil);err!=nil{t.Fatalf("mark released current date after cancellation: %v",err)}
 })

 t.Run("partial cancellation audit failure rolls back metadata and projection deletion",func(t *testing.T){
  var rollbackStaffID int64
  suffix:=fmt.Sprint(time.Now().UnixNano())
   username:="lcr-"+suffix[len(suffix)-8:]
  if err:=f.pool.QueryRow(f.ctx,`INSERT INTO users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`,f.schoolID,username).Scan(&rollbackStaffID);err!=nil{t.Fatalf("create rollback applicant account: %v",err)}
  if _,err:=f.pool.Exec(f.ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status) VALUES($1,$2,$3,'Rollback Applicant','Teacher','9876543213','active')`,rollbackStaffID,f.schoolID,username);err!=nil{t.Fatalf("create rollback applicant profile: %v",err)}
  id:=createApproved(t,rollbackStaffID,date(-15),date(1),"Partial cancellation rollback integration")
  const functionName="test_staff_leave_partial_cancel_audit_failure"
  const triggerName="trg_test_staff_leave_partial_cancel_audit_failure"
  if _,err:=f.pool.Exec(f.ctx,`CREATE OR REPLACE FUNCTION public.test_staff_leave_partial_cancel_audit_failure() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN IF NEW.action=''staff.leave.partially_cancelled'' THEN RAISE EXCEPTION ''forced partial cancellation audit failure''; END IF; RETURN NEW; END;'`);err!=nil{t.Fatalf("create partial cancellation audit failure function: %v",err)}
  if _,err:=f.pool.Exec(f.ctx,`CREATE TRIGGER trg_test_staff_leave_partial_cancel_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_leave_partial_cancel_audit_failure()`);err!=nil{t.Fatalf("create partial cancellation audit failure trigger: %v",err)}
  t.Cleanup(func(){_,_=f.pool.Exec(context.Background(),`DROP TRIGGER IF EXISTS trg_test_staff_leave_partial_cancel_audit_failure ON public.audit_events`);_,_=f.pool.Exec(context.Background(),`DROP FUNCTION IF EXISTS public.test_staff_leave_partial_cancel_audit_failure()`)})
  if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,id,"Audit rollback test");err==nil{t.Fatal("partial cancellation unexpectedly succeeded when request audit failed")}
  if _,err:=f.pool.Exec(f.ctx,`DROP TRIGGER IF EXISTS trg_test_staff_leave_partial_cancel_audit_failure ON public.audit_events`);err!=nil{t.Fatalf("drop partial cancellation audit failure trigger: %v",err)}
  if _,err:=f.pool.Exec(f.ctx,`DROP FUNCTION IF EXISTS public.test_staff_leave_partial_cancel_audit_failure()`);err!=nil{t.Fatalf("drop partial cancellation audit failure function: %v",err)}
  var status string
  var cancelledStart *time.Time
  var projections int
  if err:=f.pool.QueryRow(f.ctx,`SELECT status,cancelled_start_date FROM staff_leave_requests WHERE id=$1`,id).Scan(&status,&cancelledStart);err!=nil{t.Fatalf("read rolled-back partial request: %v",err)}
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2`,f.schoolID,id).Scan(&projections);err!=nil{t.Fatalf("count projections after audit rollback: %v",err)}
  if status!="approved"||cancelledStart!=nil||projections!=17{t.Fatalf("audit rollback left status=%q cancelled_start=%v projections=%d; want approved, nil, 17",status,cancelledStart,projections)}
 })

 t.Run("future approved leave can be fully cancelled with audit",func(t *testing.T){
  start,end:=date(10),date(11)
  id:=createApproved(t,f.staffPrincipalID,start,end,"Future cancellation integration")
  if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,id,"Employee no longer needs leave");err!=nil{t.Fatalf("fully cancel future approved leave: %v",err)}
  var status,storedStart,storedEnd,cancelStart,cancelEnd,reason string
  if err:=f.pool.QueryRow(f.ctx,`SELECT status,start_date::text,end_date::text,cancelled_start_date::text,cancelled_end_date::text,cancellation_reason
    FROM staff_leave_requests WHERE id=$1`,id).Scan(&status,&storedStart,&storedEnd,&cancelStart,&cancelEnd,&reason);err!=nil{t.Fatalf("read fully cancelled request: %v",err)}
  if status!="cancelled"||storedStart!=start||storedEnd!=end||cancelStart!=start||cancelEnd!=end||reason!="Employee no longer needs leave"{
   t.Fatalf("full cancellation state status=%q original=%s..%s cancelled=%s..%s reason=%q",status,storedStart,storedEnd,cancelStart,cancelEnd,reason)
  }
  var projectionCount,auditCount int
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2`,f.schoolID,id).Scan(&projectionCount);err!=nil{t.Fatalf("count full cancellation projections: %v",err)}
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM audit_events WHERE school_id=$1 AND actor_principal_id=$2 AND resource_id=$3 AND action='staff.leave.cancelled'`,f.schoolID,f.adminPrincipalID,fmt.Sprint(id)).Scan(&auditCount);err!=nil{t.Fatalf("count full cancellation audit: %v",err)}
  if projectionCount!=0||auditCount!=1{t.Fatalf("full cancellation projections=%d audit=%d; want 0 and 1",projectionCount,auditCount)}
 })

 t.Run("past-only approved leave cannot be cancelled",func(t *testing.T){
  start,end:=date(-30),date(-29)
  id:=createApproved(t,f.staffPrincipalID,start,end,"Past-only cancellation integration")
  if err:=f.repo.Cancel(f.ctx,f.adminPrincipalID,f.schoolID,id,"Attempt past cancellation");!errors.Is(err,ErrStaffLeaveCancellationNotAllowed){t.Fatalf("past-only cancellation error=%v, want ErrStaffLeaveCancellationNotAllowed",err)}
  var status string
  var projections int
  if err:=f.pool.QueryRow(f.ctx,`SELECT status FROM staff_leave_requests WHERE id=$1`,id).Scan(&status);err!=nil{t.Fatalf("read past-only request: %v",err)}
  if err:=f.pool.QueryRow(f.ctx,`SELECT count(*) FROM staff_attendance_records WHERE school_id=$1 AND leave_request_id=$2`,f.schoolID,id).Scan(&projections);err!=nil{t.Fatalf("count past-only projections: %v",err)}
  if status!="approved"||projections!=2{t.Fatalf("past-only request status=%q projections=%d; want approved and 2",status,projections)}
 })
}
