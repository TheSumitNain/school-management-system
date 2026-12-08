package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

func TestTimetableV26SchemaPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var ready bool
	err := pool.QueryRow(ctx, `
		SELECT to_regclass('public.timetable_periods') IS NOT NULL
		   AND to_regclass('public.timetable_entries') IS NOT NULL
		   AND to_regclass('public.ux_timetable_entries_section_slot') IS NOT NULL
		   AND to_regclass('public.ux_timetable_entries_teacher_slot') IS NOT NULL
		   AND EXISTS (
		       SELECT 1 FROM pg_trigger
		        WHERE tgname = 'trg_validate_v26_timetable_entry'
		          AND NOT tgisinternal
		   )
		   AND EXISTS (
		       SELECT 1 FROM pg_trigger
		        WHERE tgname = 'trg_guard_v26_teacher_assignment_schedule'
		          AND NOT tgisinternal
		   )
		   AND EXISTS (
		       SELECT 1 FROM pg_constraint
		        WHERE conname = 'timetable_entries_assignment_scope_fkey'
		   )
	`).Scan(&ready)
	if err != nil {
		t.Fatalf("inspect V26 timetable schema: %v", err)
	}
	if !ready {
		t.Fatal("V26 timetable tables, conflict indexes, assignment scope, or validation triggers are missing")
	}
}

func TestTimetablePeriodOverlapRejectedPostgresIntegration(t *testing.T) {
	_, pool, userID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil { t.Fatalf("begin rollback-scoped timetable test: %v", err) }
	defer func() { _ = tx.Rollback(ctx) }()

	var schoolID int64
	if err := tx.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, userID).Scan(&schoolID); err != nil {
		t.Fatalf("load school fixture: %v", err)
	}
	suffix := time.Now().UnixNano()
	var yearID int64
	if err := tx.QueryRow(ctx, `INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,
		schoolID, fmt.Sprintf("timetable-overlap-%d", suffix)).Scan(&yearID); err != nil {
		t.Fatalf("create academic year fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Period 1',TIME '09:00',TIME '09:40')`, schoolID, yearID); err != nil {
		t.Fatalf("create first timetable period: %v", err)
	}
	savepoint, err := tx.Begin(ctx)
	if err != nil { t.Fatalf("begin overlap savepoint: %v", err) }
	_, overlapErr := tx.Exec(ctx, `INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,2,'Period 2',TIME '09:30',TIME '10:10')`, schoolID, yearID)
	if rollbackErr := savepoint.Rollback(ctx); rollbackErr != nil {
		t.Fatalf("rollback overlap savepoint: %v", rollbackErr)
	}
	if overlapErr == nil {
		t.Fatal("overlapping timetable periods were accepted")
	}
}

func TestTeacherWorkloadReportPostgresIntegration(t *testing.T) {
	_,pool,userID:=newPostgresIntegrationRepository(t)
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	tx,err:=pool.Begin(ctx);if err!=nil{t.Fatalf("begin workload report test: %v",err)}
	defer func(){_=tx.Rollback(ctx)}()

	var schoolID,actorID int64
	if err=tx.QueryRow(ctx,`SELECT school_id,principal_id FROM users WHERE id=$1`,userID).Scan(&schoolID,&actorID);err!=nil{t.Fatalf("load workload actor: %v",err)}
	var schoolAdminRoleID int64
	if err=tx.QueryRow(ctx,`SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`,schoolID).Scan(&schoolAdminRoleID);err!=nil{t.Fatalf("load School Admin role: %v",err)}
	var platformAdminID int64
	err=tx.QueryRow(ctx,`SELECT ap.id FROM platform_admin_accounts pa
		JOIN auth_principals ap ON ap.id=pa.principal_id
		JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		JOIN roles r ON r.id=pr.role_id
		JOIN role_permissions rp ON rp.role_id=r.id
		JOIN permissions p ON p.id=rp.permission_id
		WHERE ap.principal_type='platform_admin' AND ap.status='active' AND r.role_key='platform_admin'
		  AND r.scope_type='platform' AND r.is_system=TRUE AND p.permission_key='platform.permissions.delegate'
		  AND p.scope_type='platform' AND p.is_active=TRUE LIMIT 1`).Scan(&platformAdminID)
	if errors.Is(err,pgx.ErrNoRows){
		var exists bool
		if checkErr:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM platform_admin_accounts)`).Scan(&exists);checkErr!=nil{t.Fatalf("check Platform Admin state: %v",checkErr)}
		if exists{t.Skip("no active Platform Admin with delegation permission available for workload fixture")}
		platformAdminID,err=NewPlatformAdminRepository(pool).bootstrapFirstInTx(ctx,tx,fmt.Sprintf("workload-%d@example.invalid",time.Now().UnixNano()),"integration-test-password-hash")
	}
	if err!=nil{t.Fatalf("resolve Platform Admin actor: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,actorID,schoolAdminRoleID,platformAdminID);err!=nil{t.Fatalf("grant School Admin role to workload actor: %v",err)}

	suffix:=time.Now().UnixNano()
	var teacherID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fmt.Sprintf("wl-%d",suffix)).Scan(&teacherID);err!=nil{t.Fatalf("create workload teacher: %v",err)}
	var teacherRoleID int64
	if err=tx.QueryRow(ctx,`SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`,schoolID).Scan(&teacherRoleID);err!=nil{t.Fatalf("load Teacher role: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Workload Teacher','Teacher','9876543218','teaching')`,teacherID,schoolID,fmt.Sprintf("WL-%d",suffix));err!=nil{t.Fatalf("create workload teacher profile: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,teacherID,teacherRoleID,actorID);err!=nil{t.Fatalf("assign Teacher role: %v",err)}
	var peerID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fmt.Sprintf("wlp-%d",suffix)).Scan(&peerID);err!=nil{t.Fatalf("create peer workload teacher: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Peer Workload Teacher','Teacher','9876543219','teaching')`,peerID,schoolID,fmt.Sprintf("WP-%d",suffix));err!=nil{t.Fatalf("create peer workload teacher profile: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,peerID,teacherRoleID,actorID);err!=nil{t.Fatalf("assign Teacher role to peer: %v",err)}

	// School Admin workload reporting is school-wide and includes every
	// same-school staff profile, regardless of Staff Type or employment status.
	// Teacher-role callers are separately restricted to their own active
	// Teaching profile by the repository authorization boundary.
	for _, fixture := range []struct {
		username, code, name, staffType, employment string
	}{
		{fmt.Sprintf("wlnt-%d", suffix), fmt.Sprintf("WNT-%d", suffix), "Workload Non-teaching", "non_teaching", "active"},
		{fmt.Sprintf("wlu-%d", suffix), fmt.Sprintf("WU-%d", suffix), "Workload Unclassified", "", "active"},
		{fmt.Sprintf("wli-%d", suffix), fmt.Sprintf("WI-%d", suffix), "Workload Inactive Teaching", "teaching", "inactive"},
	} {
		var principalID int64
		if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
			VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fixture.username).Scan(&principalID);err!=nil{
			t.Fatalf("create %s principal: %v",fixture.name,err)
		}
		if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
			VALUES($1,$2,$3,$4,'Staff','9876543220',NULLIF($5,''),$6)`,
			principalID,schoolID,fixture.code,fixture.name,fixture.staffType,fixture.employment);err!=nil{
			t.Fatalf("create %s profile: %v",fixture.name,err)
		}
	}

	var yearID,classID,sectionID,subjectID,periodID,assignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,schoolID,fmt.Sprintf("workload-year-%d",suffix)).Scan(&yearID);err!=nil{t.Fatalf("create workload year: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Workload Class %d",suffix)).Scan(&classID);err!=nil{t.Fatalf("create workload class: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`,schoolID,yearID,classID).Scan(&sectionID);err!=nil{t.Fatalf("create workload section: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Workload Subject %d",suffix)).Scan(&subjectID);err!=nil{t.Fatalf("create workload subject: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Period 1',TIME '09:00',TIME '09:40') RETURNING id`,schoolID,yearID).Scan(&periodID);err!=nil{t.Fatalf("create workload period: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,schoolID,yearID,sectionID,subjectID,teacherID,actorID).Scan(&assignmentID);err!=nil{t.Fatalf("create workload assignment: %v",err)}

	// Candidate pagination can be constrained to the exact subject, rather than
	// loading every assignment in the section and filtering it in the browser.
	var otherSubjectID int64
	if err=tx.QueryRow(ctx,`INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Other Workload Subject %d",suffix)).Scan(&otherSubjectID);err!=nil{
		t.Fatalf("create second workload subject: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6)`,schoolID,yearID,sectionID,otherSubjectID,peerID,actorID);err!=nil{
		t.Fatalf("create assignment for second subject: %v",err)
	}
	pagedAssignments,pagedTotal,err:=NewAcademicRepository(tx).ListTeacherSubjectAssignmentsPage(ctx,actorID,schoolID,yearID,sectionID,subjectID,100,0)
	if err!=nil{t.Fatalf("list subject-filtered teacher assignments: %v",err)}
	if pagedTotal!=1||len(pagedAssignments)!=1||pagedAssignments[0].ID!=assignmentID||pagedAssignments[0].SubjectID!=subjectID{
		t.Fatalf("subject-filtered page returned total=%d assignments=%+v; want only assignment %d for subject %d",pagedTotal,pagedAssignments,assignmentID,subjectID)
	}
	allPagedAssignments,allPagedTotal,err:=NewAcademicRepository(tx).ListTeacherSubjectAssignmentsPage(ctx,actorID,schoolID,yearID,sectionID,0,100,0)
	if err!=nil{t.Fatalf("list unfiltered teacher assignments: %v",err)}
	if allPagedTotal!=2||len(allPagedAssignments)!=2{
		t.Fatalf("unfiltered page total=%d assignments=%d; want both section subjects",allPagedTotal,len(allPagedAssignments))
	}
	if _,err=tx.Exec(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8)`,schoolID,yearID,sectionID,subjectID,teacherID,assignmentID,periodID,actorID);err!=nil{t.Fatalf("create Monday workload timetable entry: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,3,$8,$8)`,schoolID,yearID,sectionID,subjectID,teacherID,assignmentID,periodID,actorID);err!=nil{t.Fatalf("create Wednesday workload timetable entry: %v",err)}

	report,err:=NewAcademicRepository(tx).ListTeacherWorkloadReport(ctx,actorID,schoolID,yearID)
	if err!=nil{t.Fatalf("list School Admin workload report: %v",err)}
	if len(report)!=6{t.Fatalf("School Admin should see all five same-school staff profiles, with the scheduled teacher represented once per weekday and including Non-teaching, Unclassified and inactive employees, got %d: %+v",len(report),report)}
	teacherRows:=make(map[int]TeacherWorkloadReportRow)
	for i:=range report{if report[i].TeacherPrincipalID==teacherID{teacherRows[report[i].DayOfWeek]=report[i]}}
	for _,day:=range []int{1,3}{
		row,ok:=teacherRows[day]
		if !ok||row.TeacherName!="Workload Teacher"||row.ScheduledPeriods!=1||row.DistinctSections!=1||row.DistinctSubjects!=1||row.FirstPeriod==nil||*row.FirstPeriod!=1||row.LastPeriod==nil||*row.LastPeriod!=1{
			t.Fatalf("unexpected workload report row for day %d: %+v",day,row)
		}
	}
	if len(teacherRows)!=2{t.Fatalf("expected separate Monday and Wednesday workload rows, got %+v",teacherRows)}
	teacherReport,err:=NewAcademicRepository(tx).ListTeacherWorkloadReport(ctx,teacherID,schoolID,yearID)
	if err!=nil{t.Fatalf("list Teacher self-only workload report: %v",err)}
	if len(teacherReport)!=2||teacherReport[0].TeacherPrincipalID!=teacherID||teacherReport[1].TeacherPrincipalID!=teacherID||teacherReport[0].DayOfWeek!=1||teacherReport[1].DayOfWeek!=3{
		t.Fatalf("Teacher workload report should return only own Monday and Wednesday rows: %+v",teacherReport)
	}

	// A valid School Admin must not reuse their actor identity with a forged
	// foreign school ID, and a same-school request must not accept a foreign
	// academic-year ID.
	var foreignSchoolID,foreignYearID int64
	foreignCode:=fmt.Sprintf("TW-%d",suffix%1000000000)
	if err=tx.QueryRow(ctx,`INSERT INTO schools(name,code,status) VALUES($1,$2,'active') RETURNING id`,
		fmt.Sprintf("Workload Isolation %d",suffix),foreignCode).Scan(&foreignSchoolID);err!=nil{
		t.Fatalf("create foreign workload school: %v",err)
	}
	if err=tx.QueryRow(ctx,`INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,
		foreignSchoolID,fmt.Sprintf("foreign-workload-year-%d",suffix)).Scan(&foreignYearID);err!=nil{
		t.Fatalf("create foreign workload academic year: %v",err)
	}
	if _,err=NewAcademicRepository(tx).ListTeacherWorkloadReport(ctx,actorID,foreignSchoolID,yearID);!errors.Is(err,ErrTimetableAccessDenied){
		t.Fatalf("forged foreign-school workload scope error=%v; want access denied",err)
	}
	if _,err=NewAcademicRepository(tx).ListTeacherWorkloadReport(ctx,actorID,schoolID,foreignYearID);!errors.Is(err,ErrTimetableNotFound){
		t.Fatalf("foreign academic-year workload scope error=%v; want not found",err)
	}
	// Ending a Subject Teacher assignment must explicitly resolve every linked
	// weekly row and commit replacements/removals, assignment end date and audits atomically.
	var oldEffectiveFrom time.Time
	if err=tx.QueryRow(ctx,`SELECT effective_from FROM teacher_subject_assignments WHERE id=$1`,assignmentID).Scan(&oldEffectiveFrom);err!=nil{
		t.Fatalf("load old assignment effective start: %v",err)
	}
	var replacementAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2027-02-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,peerID,actorID).Scan(&replacementAssignmentID);err!=nil{
		t.Fatalf("create replacement subject assignment: %v",err)
	}
	entryRows,err:=tx.Query(ctx,`SELECT id FROM timetable_entries WHERE teacher_subject_assignment_id=$1 ORDER BY day_of_week`,assignmentID)
	if err!=nil{t.Fatalf("load timetable dependencies for resolution: %v",err)}
	entryIDs:=make([]int64,0,2)
	for entryRows.Next(){var id int64;if scanErr:=entryRows.Scan(&id);scanErr!=nil{entryRows.Close();t.Fatal(scanErr)};entryIDs=append(entryIDs,id)}
	if err=entryRows.Err();err!=nil{entryRows.Close();t.Fatal(err)};entryRows.Close()
	if len(entryIDs)!=2{t.Fatalf("expected two linked timetable rows before resolution, got %v",entryIDs)}
	resolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&replacementAssignmentID},
		{TimetableEntryID:entryIDs[1],Remove:true},
	}
	if _,futureErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom.AddDate(0,0,1),resolutions);!errors.Is(futureErr,ErrTimetableAssignmentEndDateMustBeToday){
		t.Fatalf("linked weekly timetable should reject a future Effective To date, got %v",futureErr)
	}
	if _,staleErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,nil);!errors.Is(staleErr,ErrAcademicImpactChanged){
		t.Fatalf("ending with an incomplete dependency resolution should require a refreshed explicit choice, got %v",staleErr)
	}
	// Duplicate and unknown timetable IDs must not be accepted as a complete live resolution set.
	duplicateResolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&replacementAssignmentID},
		{TimetableEntryID:entryIDs[0],Remove:true},
	}
	if _,duplicateErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,duplicateResolutions);!errors.Is(duplicateErr,ErrAcademicImpactChanged){
		t.Fatalf("duplicate timetable-entry resolution error=%v; want ErrAcademicImpactChanged",duplicateErr)
	}
	unknownResolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&replacementAssignmentID},
		{TimetableEntryID:entryIDs[1]+999999,Remove:true},
	}
	if _,unknownErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,unknownResolutions);!errors.Is(unknownErr,ErrAcademicImpactChanged){
		t.Fatalf("unknown timetable-entry resolution error=%v; want ErrAcademicImpactChanged",unknownErr)
	}
	// The source assignment itself can never be used as its own replacement.
	selfReplacement:=assignmentID
	selfReplacementResolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&selfReplacement},
		{TimetableEntryID:entryIDs[1],Remove:true},
	}
	if _,selfErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,selfReplacementResolutions);!errors.Is(selfErr,ErrInvalidAcademicInput){
		t.Fatalf("self-replacement resolution error=%v; want ErrInvalidAcademicInput",selfErr)
	}
	// A revoked replacement assignment must not be accepted. Use a dedicated
	// candidate so the immutable history row stays revoked while the valid
	// replacement remains available to the later eligibility checks.
	var revokedCandidateID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fmt.Sprintf("wlr-%d",suffix)).Scan(&revokedCandidateID);err!=nil{
		t.Fatalf("create revoked replacement candidate: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Revoked Candidate Teacher','Teacher','9876543222','teaching')`,revokedCandidateID,schoolID,fmt.Sprintf("WR-%d",suffix));err!=nil{
		t.Fatalf("create revoked replacement candidate profile: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,revokedCandidateID,teacherRoleID,actorID);err!=nil{
		t.Fatalf("assign Teacher role to revoked replacement candidate: %v",err)
	}
	var revokedReplacementAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,schoolID,yearID,sectionID,subjectID,revokedCandidateID,actorID).Scan(&revokedReplacementAssignmentID);err!=nil{
		t.Fatalf("create revoked replacement assignment fixture: %v",err)
	}
	if _,err=tx.Exec(ctx,`UPDATE teacher_subject_assignments SET revoked_at=NOW() WHERE id=$1`,revokedReplacementAssignmentID);err!=nil{
		t.Fatalf("revoke replacement assignment fixture: %v",err)
	}
	revokedResolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&revokedReplacementAssignmentID},
		{TimetableEntryID:entryIDs[1],Remove:true},
	}
	if _,revokedErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,revokedResolutions);!errors.Is(revokedErr,ErrInvalidAcademicInput){
		t.Fatalf("revoked replacement resolution error=%v; want ErrInvalidAcademicInput",revokedErr)
	}
	// An assignment whose inclusive end date is before today is not an
	// eligible timetable replacement, even if its teacher is otherwise active.
	var expiredTeacherID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fmt.Sprintf("wle-%d",suffix)).Scan(&expiredTeacherID);err!=nil{
		t.Fatalf("create expired-candidate teacher: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
		VALUES($1,$2,$3,'Expired Candidate Teacher','Teacher','9876543221','teaching')`,expiredTeacherID,schoolID,fmt.Sprintf("WE-%d",suffix));err!=nil{
		t.Fatalf("create expired-candidate teacher profile: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,expiredTeacherID,teacherRoleID,actorID);err!=nil{
		t.Fatalf("assign Teacher role to expired-candidate teacher: %v",err)
	}
	var expiredAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,(NOW() AT TIME ZONE 'Asia/Kolkata')::date-2,(NOW() AT TIME ZONE 'Asia/Kolkata')::date-1) RETURNING id`,
		schoolID,yearID,sectionID,subjectID,expiredTeacherID,actorID).Scan(&expiredAssignmentID);err!=nil{
		t.Fatalf("create expired replacement assignment fixture: %v",err)
	}
	expiredResolutions:=[]TeacherAssignmentTimetableResolution{
		{TimetableEntryID:entryIDs[0],ReplacementAssignmentID:&expiredAssignmentID},
		{TimetableEntryID:entryIDs[1],Remove:true},
	}
	if _,expiredErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,expiredResolutions);!errors.Is(expiredErr,ErrInvalidAcademicInput){
		t.Fatalf("expired replacement resolution error=%v; want ErrInvalidAcademicInput",expiredErr)
	}
	// An inactive employee cannot receive a Teacher role or a teacher assignment:
	// the database guards reject that impossible replacement fixture before the
	// assignment-resolution workflow can ever observe it.
	var inactiveTeacherID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,'integration-test-password-hash','active') RETURNING principal_id`,schoolID,fmt.Sprintf("wlic-%d",suffix)).Scan(&inactiveTeacherID);err!=nil{
		t.Fatalf("create inactive replacement teacher: %v",err)
	}
	if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status)
		VALUES($1,$2,$3,'Inactive Candidate Teacher','Teacher','9876543223','teaching','inactive')`,inactiveTeacherID,schoolID,fmt.Sprintf("WIC-%d",suffix));err!=nil{
		t.Fatalf("create inactive replacement teacher profile: %v",err)
	}
	if _,err=tx.Exec(ctx,`SAVEPOINT inactive_teacher_role_rejection`);err!=nil{
		t.Fatalf("create inactive Teacher role rejection savepoint: %v",err)
	}
	if _,inactiveRoleErr:=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,inactiveTeacherID,teacherRoleID,actorID);inactiveRoleErr==nil{
		t.Fatal("inactive employee unexpectedly received the Teacher role")
	}
	// PostgreSQL marks the transaction aborted after the expected constraint
	// violation. Roll back only that statement before continuing the fixture.
	if _,err=tx.Exec(ctx,`ROLLBACK TO SAVEPOINT inactive_teacher_role_rejection`);err!=nil{
		t.Fatalf("rollback inactive Teacher role rejection: %v",err)
	}
	if _,err=tx.Exec(ctx,`RELEASE SAVEPOINT inactive_teacher_role_rejection`);err!=nil{
		t.Fatalf("release inactive Teacher role rejection savepoint: %v",err)
	}
	// The teacher must also retain the active system Teacher role. Revocation
	// is intentionally irreversible, so isolate this negative-path fixture in
	// a savepoint and roll it back rather than trying to reactivate role history.
	if _,err=tx.Exec(ctx,`SAVEPOINT replacement_teacher_role_revocation`);err!=nil{
		t.Fatalf("create replacement Teacher role revocation savepoint: %v",err)
	}
	if _,err=tx.Exec(ctx,`UPDATE principal_roles SET revoked_at=NOW() WHERE principal_id=$1 AND role_id=$2 AND revoked_at IS NULL`,peerID,teacherRoleID);err!=nil{
		t.Fatalf("revoke replacement Teacher role fixture: %v",err)
	}
	if _,roleErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,resolutions);!errors.Is(roleErr,ErrInvalidAcademicInput){
		t.Fatalf("replacement without active Teacher role error=%v; want ErrInvalidAcademicInput",roleErr)
	}
	if _,err=tx.Exec(ctx,`ROLLBACK TO SAVEPOINT replacement_teacher_role_revocation`);err!=nil{
		t.Fatalf("rollback replacement Teacher role revocation fixture: %v",err)
	}
	if _,err=tx.Exec(ctx,`RELEASE SAVEPOINT replacement_teacher_role_revocation`);err!=nil{
		t.Fatalf("release replacement Teacher role revocation savepoint: %v",err)
	}
	var unchangedEnd *time.Time
	if err=tx.QueryRow(ctx,`SELECT effective_to FROM teacher_subject_assignments WHERE id=$1`,assignmentID).Scan(&unchangedEnd);err!=nil||unchangedEnd!=nil{
		t.Fatalf("incomplete resolution partially ended the assignment: end=%v err=%v",unchangedEnd,err)
	}
	if _,err=tx.Exec(ctx,`CREATE OR REPLACE FUNCTION public.test_fail_timetable_assignment_end_audit() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			IF NEW.action='school.timetable.entry.deleted_for_assignment_end' THEN
				RAISE EXCEPTION 'forced timetable assignment-end audit failure';
			END IF;
			RETURN NEW;
		END $$`);err!=nil{t.Fatalf("create timetable audit failure function: %v",err)}
	if _,err=tx.Exec(ctx,`CREATE TRIGGER trg_test_fail_timetable_assignment_end_audit
		BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION public.test_fail_timetable_assignment_end_audit()`);err!=nil{t.Fatalf("create timetable audit failure trigger: %v",err)}
	if _,auditErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,resolutions);auditErr==nil{
		t.Fatal("assignment end succeeded despite a timetable-removal audit failure")
	}
	var rollbackOldRows,rollbackReplacementRows int
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,assignmentID).Scan(&rollbackOldRows);err!=nil||rollbackOldRows!=2{
		t.Fatalf("failed audit partially changed old timetable rows: count=%d err=%v",rollbackOldRows,err)
	}
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,replacementAssignmentID).Scan(&rollbackReplacementRows);err!=nil||rollbackReplacementRows!=0{
		t.Fatalf("failed audit left replacement timetable rows behind: count=%d err=%v",rollbackReplacementRows,err)
	}
	if _,err=tx.Exec(ctx,`DROP TRIGGER trg_test_fail_timetable_assignment_end_audit ON audit_events`);err!=nil{t.Fatalf("drop timetable audit failure trigger: %v",err)}
	if _,err=tx.Exec(ctx,`DROP FUNCTION public.test_fail_timetable_assignment_end_audit()`);err!=nil{t.Fatalf("drop timetable audit failure function: %v",err)}
	// A replacement audit failure must roll back the reassignment as well as
	// the eventual assignment end, not just the removal path tested above.
	if _,err=tx.Exec(ctx,`CREATE OR REPLACE FUNCTION public.test_fail_timetable_replacement_audit() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN
			IF NEW.action='school.timetable.entry.reassigned_for_assignment_end' THEN
				RAISE EXCEPTION 'forced timetable replacement audit failure';
			END IF;
			RETURN NEW;
		END $$`);err!=nil{t.Fatalf("create timetable replacement audit failure function: %v",err)}
	if _,err=tx.Exec(ctx,`CREATE TRIGGER trg_test_fail_timetable_replacement_audit
		BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION public.test_fail_timetable_replacement_audit()`);err!=nil{t.Fatalf("create timetable replacement audit failure trigger: %v",err)}
	if _,replacementAuditErr:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,resolutions);replacementAuditErr==nil{
		t.Fatal("assignment end succeeded despite a timetable-replacement audit failure")
	}
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,assignmentID).Scan(&rollbackOldRows);err!=nil||rollbackOldRows!=2{
		t.Fatalf("replacement audit failure partially changed old timetable rows: count=%d err=%v",rollbackOldRows,err)
	}
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,replacementAssignmentID).Scan(&rollbackReplacementRows);err!=nil||rollbackReplacementRows!=0{
		t.Fatalf("replacement audit failure left replacement timetable rows behind: count=%d err=%v",rollbackReplacementRows,err)
	}
	if err=tx.QueryRow(ctx,`SELECT effective_to FROM teacher_subject_assignments WHERE id=$1`,assignmentID).Scan(&unchangedEnd);err!=nil||unchangedEnd!=nil{
		t.Fatalf("replacement audit failure partially ended source assignment: end=%v err=%v",unchangedEnd,err)
	}
	if _,err=tx.Exec(ctx,`DROP TRIGGER trg_test_fail_timetable_replacement_audit ON audit_events`);err!=nil{t.Fatalf("drop timetable replacement audit failure trigger: %v",err)}
	if _,err=tx.Exec(ctx,`DROP FUNCTION public.test_fail_timetable_replacement_audit()`);err!=nil{t.Fatalf("drop timetable replacement audit failure function: %v",err)}
	// Capture the underlying PostgreSQL trigger/constraint error before the
	// repository intentionally maps it to a public domain error. Each probe is
	// isolated in a savepoint and rolled back, so the fixture remains unchanged.
	updateProbe,probeErr:=tx.Begin(ctx)
	if probeErr!=nil{t.Fatalf("begin raw replacement update probe: %v",probeErr)}
	_,probeErr=updateProbe.Exec(ctx,`UPDATE timetable_entries
		SET teacher_principal_id=$1,teacher_subject_assignment_id=$2,updated_by_principal_id=$3,updated_at=NOW()
		WHERE id=$4 AND school_id=$5 AND academic_year_id=$6 AND teacher_subject_assignment_id=$7`,
		peerID,replacementAssignmentID,actorID,entryIDs[0],schoolID,yearID,assignmentID)
	if probeErr!=nil{
		_ = updateProbe.Rollback(ctx)
		t.Fatalf("raw replacement UPDATE failed before domain error mapping: %v",probeErr)
	}
	if rollbackErr:=updateProbe.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback raw replacement update probe: %v",rollbackErr)}
	deleteProbe,probeErr:=tx.Begin(ctx)
	if probeErr!=nil{t.Fatalf("begin raw timetable removal probe: %v",probeErr)}
	_,probeErr=deleteProbe.Exec(ctx,`DELETE FROM timetable_entries
		WHERE id=$1 AND school_id=$2 AND academic_year_id=$3 AND teacher_subject_assignment_id=$4`,
		entryIDs[1],schoolID,yearID,assignmentID)
	if probeErr!=nil{
		_ = deleteProbe.Rollback(ctx)
		t.Fatalf("raw timetable DELETE failed before domain error mapping: %v",probeErr)
	}
	if rollbackErr:=deleteProbe.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback raw timetable removal probe: %v",rollbackErr)}
	resolved,err:=NewAcademicRepository(tx).EndTeacherSubjectAssignmentWithResolutions(ctx,actorID,schoolID,assignmentID,oldEffectiveFrom,resolutions)
	if err!=nil{t.Fatalf("end assignment with explicit timetable resolutions: %v",err)}
	if resolved==nil||resolved.ReplacedEntries!=1||resolved.RemovedEntries!=1{
		t.Fatalf("unexpected timetable resolution result: %+v",resolved)
	}
	var oldEnd *time.Time
	if err=tx.QueryRow(ctx,`SELECT effective_to FROM teacher_subject_assignments WHERE id=$1`,assignmentID).Scan(&oldEnd);err!=nil||oldEnd==nil{
		t.Fatalf("old assignment end date not persisted: end=%v err=%v",oldEnd,err)
	}
	var replacementCount,remainingOldCount int
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,replacementAssignmentID).Scan(&replacementCount);err!=nil||replacementCount!=1{
		t.Fatalf("replacement timetable row not retained: count=%d err=%v",replacementCount,err)
	}
	if err=tx.QueryRow(ctx,`SELECT COUNT(*)::integer FROM timetable_entries WHERE teacher_subject_assignment_id=$1`,assignmentID).Scan(&remainingOldCount);err!=nil||remainingOldCount!=0{
		t.Fatalf("old timetable dependencies remain after explicit resolution: count=%d err=%v",remainingOldCount,err)
	}

}

