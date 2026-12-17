package repository

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"school-management-system/internal/schooltime"
)

func TestStaffSubstitutionV60DatabaseGuardsPostgresIntegration(t *testing.T) {
	_,pool,userID:=newPostgresIntegrationRepository(t)
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second)
	defer cancel()
	tx,err:=pool.Begin(ctx)
	if err!=nil{t.Fatalf("begin rollback-scoped substitution test: %v",err)}
	defer func(){_=tx.Rollback(ctx)}()

	var schoolID,actorPrincipalID int64
	if err=tx.QueryRow(ctx,`SELECT school_id,principal_id FROM users WHERE id=$1`,userID).Scan(&schoolID,&actorPrincipalID);err!=nil{t.Fatalf("load actor fixture: %v",err)}
	ctx = integrationSchoolCalendarContextForSchool(t, ctx, pool, schoolID)

	// Teacher assignments require an active School Admin actor. Resolve or
	// create a rollback-scoped Platform Admin exactly as the academic V17 tests do.
	var schoolAdminRoleID int64
	if err=tx.QueryRow(ctx,`SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE`,schoolID).Scan(&schoolAdminRoleID);err!=nil{t.Fatalf("load School Admin role: %v",err)}
	var platformAdminPrincipalID int64
	err=tx.QueryRow(ctx,`SELECT ap.id FROM platform_admin_accounts pa
		JOIN auth_principals ap ON ap.id=pa.principal_id
		JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		JOIN roles r ON r.id=pr.role_id
		JOIN role_permissions rp ON rp.role_id=r.id
		JOIN permissions p ON p.id=rp.permission_id
		WHERE ap.principal_type='platform_admin' AND ap.status='active'
		  AND r.role_key='platform_admin' AND r.scope_type='platform' AND r.is_system=TRUE
		  AND p.permission_key='platform.permissions.delegate' AND p.scope_type='platform' AND p.is_active=TRUE
		LIMIT 1`).Scan(&platformAdminPrincipalID)
	if errors.Is(err,pgx.ErrNoRows){
		var bootstrapExists bool
		if checkErr:=tx.QueryRow(ctx,`SELECT EXISTS(SELECT 1 FROM platform_admin_accounts)
			OR EXISTS(SELECT 1 FROM principal_roles pr JOIN roles r ON r.id=pr.role_id
				WHERE r.principal_type='platform_admin' AND r.scope_type='platform' AND r.role_key='platform_admin')`).Scan(&bootstrapExists);checkErr!=nil{t.Fatalf("check Platform Admin bootstrap state: %v",checkErr)}
		if bootstrapExists{t.Skip("Platform Admin bootstrap exists but no active administrator has platform.permissions.delegate")}
		platformAdminPrincipalID,err=NewPlatformAdminRepository(pool).bootstrapFirstInTx(ctx,tx,fmt.Sprintf("substitution-test-%d@example.invalid",time.Now().UnixNano()),"integration-test-password-hash")
	}
	if err!=nil{t.Fatalf("resolve rollback-scoped Platform Admin actor: %v",err)}
	if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,actorPrincipalID,schoolAdminRoleID,platformAdminPrincipalID);err!=nil{t.Fatalf("grant School Admin role to test actor: %v",err)}

	suffix:=time.Now().UnixNano()
	var originalUserID,originalID,substituteUserID,substituteID,secondOriginalUserID,secondOriginalID int64
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,$3,'active') RETURNING id,principal_id`,schoolID,fmt.Sprintf("original-%d",suffix),"integration-test-password-hash").Scan(&originalUserID,&originalID);err!=nil{t.Fatalf("create original teacher user: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,$3,'active') RETURNING id,principal_id`,schoolID,fmt.Sprintf("substitute-%d",suffix),"integration-test-password-hash").Scan(&substituteUserID,&substituteID);err!=nil{t.Fatalf("create substitute user: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO users(school_id,username,password_hash,status)
		VALUES($1,$2,$3,'active') RETURNING id,principal_id`,schoolID,fmt.Sprintf("second-orig-%d",suffix),"integration-test-password-hash").Scan(&secondOriginalUserID,&secondOriginalID);err!=nil{t.Fatalf("create second original teacher user: %v",err)}
	var teacherRoleID int64
	if err=tx.QueryRow(ctx,`SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`,schoolID).Scan(&teacherRoleID);err!=nil{t.Fatalf("load Teacher role: %v",err)}
	for _,staff:=range []struct{id int64;code,name string}{{originalID,fmt.Sprintf("OR-%d",suffix),"Original Teacher"},{substituteID,fmt.Sprintf("SU-%d",suffix),"Substitute Teacher"},{secondOriginalID,fmt.Sprintf("OR2-%d",suffix),"Second Original Teacher"}} {
		if _,err=tx.Exec(ctx,`INSERT INTO staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type)
			VALUES($1,$2,$3,$4,'Teacher','9876543210','teaching')`,staff.id,schoolID,staff.code,staff.name);err!=nil{t.Fatalf("create staff profile %s: %v",staff.name,err)}
	}

	for _,teacherID:=range []int64{originalID,substituteID,secondOriginalID}{
		if _,err=tx.Exec(ctx,`INSERT INTO principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,teacherID,teacherRoleID,actorPrincipalID);err!=nil{t.Fatalf("assign Teacher role to %d: %v",teacherID,err)}
	}

	var yearID,classID,sectionID,subjectID,periodID,originalAssignmentID,substituteAssignmentID,timetableEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO academic_years(school_id,name,starts_on,ends_on,status)
		VALUES($1,$2,DATE '2026-04-01',DATE '2027-03-31','active') RETURNING id`,schoolID,fmt.Sprintf("substitution-year-%d",suffix)).Scan(&yearID);err!=nil{t.Fatalf("create academic year: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO classes(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Substitution Class %d",suffix)).Scan(&classID);err!=nil{t.Fatalf("create class: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`,schoolID,yearID,classID).Scan(&sectionID);err!=nil{t.Fatalf("create section: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO subjects(school_id,name) VALUES($1,$2) RETURNING id`,schoolID,fmt.Sprintf("Substitution Subject %d",suffix)).Scan(&subjectID);err!=nil{t.Fatalf("create subject: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,1,'Period 1',TIME '09:00',TIME '09:40') RETURNING id`,schoolID,yearID).Scan(&periodID);err!=nil{t.Fatalf("create period: %v",err)}
	var secondPeriodID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,2,'Period 2',TIME '10:00',TIME '10:40') RETURNING id`,schoolID,yearID).Scan(&secondPeriodID);err!=nil{t.Fatalf("create second period: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,actorPrincipalID).Scan(&originalAssignmentID);err!=nil{t.Fatalf("assign original teacher: %v",err)}
	// The assignment must cover both future substitutions and the past
	// completed-history fixture below; its effective date begins with this AY.
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,substituteID,actorPrincipalID).Scan(&substituteAssignmentID);err!=nil{t.Fatalf("assign substitute teacher: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,'Original room',$8,$8) RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,originalAssignmentID,periodID,originalID).Scan(&timetableEntryID);err!=nil{t.Fatalf("create recurring timetable entry: %v",err)}

	// Derive all fixture dates from the authenticated school's configured
	// calendar. A fixed IST offset would make this integration test pass only
	// for schools in one timezone and could hide school-local date regressions.
	calendar,calendarErr:=schooltime.CalendarFromContext(ctx)
	if calendarErr!=nil { t.Fatalf("load school calendar from integration context: %v",calendarErr) }
	schoolToday,calendarErr:=calendar.TodayDateAt(time.Now())
	if calendarErr!=nil { t.Fatalf("derive school-local fixture date: %v",calendarErr) }
	today,todayParseErr:=time.Parse("2006-01-02",schoolToday)
	if todayParseErr!=nil { t.Fatalf("parse school-local fixture date %q: %v",schoolToday,todayParseErr) }
	daysUntilMonday:=(int(time.Monday)-int(today.Weekday())+7)%7
	if daysUntilMonday==0 { daysUntilMonday=7 }
	coverDateValue:=today.AddDate(0,0,daysUntilMonday)
	coverDate:=coverDateValue.Format("2006-01-02")
	pastCoverDate:=coverDateValue.AddDate(0,0,-14).Format("2006-01-02")
	candidateRepo:=NewAcademicRepository(tx)

	// An inclusive final working date must not be exceeded by either side of
	// a dated cover, even while employment_status remains active.
	afterFinalWorkDate:=coverDateValue.AddDate(0,0,-1).Format("2006-01-02")
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=$2::date,employment_end_reason='relieved' WHERE school_id=$1 AND principal_id=$3",schoolID,afterFinalWorkDate,substituteID);err!=nil { t.Fatalf("set substitute final working date: %v",err) }
	expiredSubstituteCandidates,expiredCandidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if expiredCandidateErr!=nil { t.Fatalf("list candidates after substitute final working date: %v",expiredCandidateErr) }
	for _,candidate:=range expiredSubstituteCandidates { if candidate.PrincipalID==substituteID { t.Fatalf("substitute after final working date remained eligible: %+v",candidate) } }
	expiredSubstituteInsert,beginErr:=tx.Begin(ctx)
	if beginErr!=nil { t.Fatalf("begin expired-substitute database guard savepoint: %v",beginErr) }
	_,expiredSubstituteInsertErr:=expiredSubstituteInsert.Exec(ctx,"INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id) VALUES($1,$2,$3,$4::date,$5,$6,'Expired substitute must be rejected',$5)",schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID)
	if rollbackErr:=expiredSubstituteInsert.Rollback(ctx);rollbackErr!=nil { t.Fatalf("rollback expired-substitute database guard savepoint: %v",rollbackErr) }
	if expiredSubstituteInsertErr==nil { t.Fatal("database accepted a substitute after their inclusive final working date") }
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=NULL,employment_end_reason=NULL WHERE school_id=$1 AND principal_id=$2",schoolID,substituteID);err!=nil { t.Fatalf("restore substitute employment dates: %v",err) }

	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=$2::date,employment_end_reason='relieved' WHERE school_id=$1 AND principal_id=$3",schoolID,afterFinalWorkDate,originalID);err!=nil { t.Fatalf("set original teacher final working date: %v",err) }
	expiredOriginalCandidates,expiredOriginalErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if expiredOriginalErr!=nil { t.Fatalf("list candidates after original teacher final working date: %v",expiredOriginalErr) }
	if len(expiredOriginalCandidates)!=0 { t.Fatalf("lesson after original teacher final working date should not expose substitute candidates: %+v",expiredOriginalCandidates) }
	expiredOriginalInsert,beginErr:=tx.Begin(ctx)
	if beginErr!=nil { t.Fatalf("begin expired-original database guard savepoint: %v",beginErr) }
	_,expiredOriginalInsertErr:=expiredOriginalInsert.Exec(ctx,"INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id) VALUES($1,$2,$3,$4::date,$5,$6,'Expired original teacher must be rejected',$5)",schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID)
	if rollbackErr:=expiredOriginalInsert.Rollback(ctx);rollbackErr!=nil { t.Fatalf("rollback expired-original database guard savepoint: %v",rollbackErr) }
	if expiredOriginalInsertErr==nil { t.Fatal("database accepted a cover after the original teacher's inclusive final working date") }
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=NULL,employment_end_reason=NULL WHERE school_id=$1 AND principal_id=$2",schoolID,originalID);err!=nil { t.Fatalf("restore original teacher employment dates: %v",err) }

	// The final working date is inclusive for both teachers: candidate lookup
	// and the database trigger must allow a cover on that exact date.
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=$2::date,employment_end_reason='relieved' WHERE school_id=$1 AND principal_id=$3",schoolID,coverDate,substituteID);err!=nil { t.Fatalf("set substitute final working date equal to cover date: %v",err) }
	inclusiveSubstituteCandidates,inclusiveCandidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if inclusiveCandidateErr!=nil { t.Fatalf("list candidates on substitute final working date: %v",inclusiveCandidateErr) }
	foundInclusiveSubstitute:=false
	for _,candidate:=range inclusiveSubstituteCandidates { if candidate.PrincipalID==substituteID { foundInclusiveSubstitute=true } }
	if !foundInclusiveSubstitute { t.Fatalf("substitute should remain eligible on inclusive final working date: %+v",inclusiveSubstituteCandidates) }
	inclusiveSubstituteSavepoint,savepointErr:=tx.Begin(ctx)
	if savepointErr!=nil { t.Fatalf("begin inclusive substitute final-date savepoint: %v",savepointErr) }
	if _,err=inclusiveSubstituteSavepoint.Exec(ctx,"INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id) VALUES($1,$2,$3,$4::date,$5,$6,'Inclusive substitute final working date',$5)",schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID);err!=nil { _=inclusiveSubstituteSavepoint.Rollback(ctx); t.Fatalf("database should allow substitute cover on inclusive final working date: %v",err) }
	if err=inclusiveSubstituteSavepoint.Rollback(ctx);err!=nil { t.Fatalf("rollback inclusive substitute final-date savepoint: %v",err) }
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=NULL,employment_end_reason=NULL WHERE school_id=$1 AND principal_id=$2",schoolID,substituteID);err!=nil { t.Fatalf("restore substitute employment date after inclusive check: %v",err) }

	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=$2::date,employment_end_reason='relieved' WHERE school_id=$1 AND principal_id=$3",schoolID,coverDate,originalID);err!=nil { t.Fatalf("set original teacher final working date equal to cover date: %v",err) }
	inclusiveOriginalCandidates,inclusiveOriginalErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if inclusiveOriginalErr!=nil { t.Fatalf("list candidates on original teacher final working date: %v",inclusiveOriginalErr) }
	if len(inclusiveOriginalCandidates)!=1||inclusiveOriginalCandidates[0].PrincipalID!=substituteID { t.Fatalf("original teacher should remain eligible on inclusive final working date: %+v",inclusiveOriginalCandidates) }
	inclusiveOriginalSavepoint,originalSavepointErr:=tx.Begin(ctx)
	if originalSavepointErr!=nil { t.Fatalf("begin inclusive original final-date savepoint: %v",originalSavepointErr) }
	if _,err=inclusiveOriginalSavepoint.Exec(ctx,"INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id) VALUES($1,$2,$3,$4::date,$5,$6,'Inclusive original final working date',$5)",schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID);err!=nil { _=inclusiveOriginalSavepoint.Rollback(ctx); t.Fatalf("database should allow cover on original teacher inclusive final working date: %v",err) }
	if err=inclusiveOriginalSavepoint.Rollback(ctx);err!=nil { t.Fatalf("rollback inclusive original final-date savepoint: %v",err) }
	if _,err=tx.Exec(ctx,"UPDATE staff_profiles SET employment_end_date=NULL,employment_end_reason=NULL WHERE school_id=$1 AND principal_id=$2",schoolID,originalID);err!=nil { t.Fatalf("restore original teacher employment date after inclusive check: %v",err) }

	candidates,candidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if candidateErr!=nil{t.Fatalf("list eligible substitute candidates: %v",candidateErr)}
	if len(candidates)!=1||candidates[0].PrincipalID!=substituteID||candidates[0].DailyCoverCount!=0||candidates[0].WeeklyCoverCount!=0{t.Fatalf("unexpected eligible substitute candidates before cover: %+v",candidates)}
	uncoveredRepo:=NewAcademicRepository(tx)
	uncoveredDecision,uncoveredErr:=uncoveredRepo.MarkStaffSubstitutionUncovered(ctx,actorPrincipalID,schoolID,timetableEntryID,coverDate,"No eligible substitute accepted the cover")
	if uncoveredErr!=nil{t.Fatalf("record explicit uncovered decision: %v",uncoveredErr)}
	if uncoveredDecision.Status!="open"||uncoveredDecision.OriginalTeacherName==""||uncoveredDecision.PeriodNumber!=1{
		t.Fatalf("unexpected open uncovered decision snapshot: %+v",uncoveredDecision)
	}
	_,duplicateUncoveredErr:=uncoveredRepo.MarkStaffSubstitutionUncovered(ctx,actorPrincipalID,schoolID,timetableEntryID,coverDate,"Duplicate uncovered declaration")
	if !errors.Is(duplicateUncoveredErr,ErrStaffSubstitutionUncoveredConflict){
		t.Fatalf("expected one open uncovered decision per lesson/date, got %v",duplicateUncoveredErr)
	}
	var substitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Cover for approved absence',$5) RETURNING id`,schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID).Scan(&substitutionID);err!=nil{t.Fatalf("create valid dated substitution: %v",err)}
	// A substitute teacher sees their own future dated cover in the
	// timetable read workflow, while the original teacher does not see it as
	// an assigned cover. The recurring timetable remains a separate record.
	ownCoverRepo := NewAcademicRepository(tx)
	ownCovers, ownCoverErr := ownCoverRepo.ListMyTimetableSubstitutionCovers(ctx, substituteID, schoolID, yearID, 1, 50)
	if ownCoverErr != nil { t.Fatalf("list substitute teacher's own dated covers: %v", ownCoverErr) }
	if ownCovers.Total != 1 || len(ownCovers.Items) != 1 || ownCovers.Items[0].ID != substitutionID || ownCovers.Items[0].SubstituteTeacherPrincipalID != substituteID {
		t.Fatalf("substitute should see only their own active future cover: %+v", ownCovers)
	}
	originalCovers, originalCoverErr := ownCoverRepo.ListMyTimetableSubstitutionCovers(ctx, originalID, schoolID, yearID, 1, 50)
	if originalCoverErr != nil { t.Fatalf("list original teacher's own dated covers: %v", originalCoverErr) }
	if originalCovers.Total != 0 || len(originalCovers.Items) != 0 {
		t.Fatalf("original teacher must not see another teacher's substitute assignment: %+v", originalCovers)
	}
	var uncoveredStatus string
	var uncoveredResolvedSubstitutionID int64
	if err=tx.QueryRow(ctx,`SELECT status,resolved_substitution_id FROM staff_substitution_uncovered_periods WHERE id=$1`,uncoveredDecision.ID).Scan(&uncoveredStatus,&uncoveredResolvedSubstitutionID);err!=nil{
		t.Fatalf("read uncovered decision after assignment: %v",err)
	}
	if uncoveredStatus!="resolved"||uncoveredResolvedSubstitutionID!=substitutionID{
		t.Fatalf("assignment must atomically resolve uncovered decision: status=%s substitution=%d want=%d",uncoveredStatus,uncoveredResolvedSubstitutionID,substitutionID)
	}
	var uncoveredAuditCount int
	if err=tx.QueryRow(ctx,`SELECT COUNT(*) FROM audit_events WHERE school_id=$1 AND resource_type='staff_substitution_uncovered_period' AND resource_id=$2`,schoolID,fmt.Sprint(uncoveredDecision.ID)).Scan(&uncoveredAuditCount);err!=nil{
		t.Fatalf("count uncovered decision audit events: %v",err)
	}
	if uncoveredAuditCount!=2{t.Fatalf("expected marked and resolved audit events, got %d",uncoveredAuditCount)}
	candidates,candidateErr=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,coverDate)
	if candidateErr!=nil{t.Fatalf("refresh eligible candidates after cover assignment: %v",candidateErr)}
	if len(candidates)!=0{t.Fatalf("active cover conflict must remove substitute from candidate list: %+v",candidates)}
	var replacementAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,sectionID,subjectID,secondOriginalID,actorPrincipalID).Scan(&replacementAssignmentID);err!=nil{t.Fatalf("assign replacement teacher: %v",err)}


	// List reads expose only a boolean history signal; they do not load or
	// serialize the substitution records themselves.
	timetableRepo := NewAcademicRepository(tx)
	listedEntries, listErr := timetableRepo.ListTimetableEntries(ctx, actorPrincipalID, schoolID, yearID, 0, 0)
	if listErr != nil { t.Fatalf("list timetable entries with substitution history: %v", listErr) }
	foundHistory := false
	for _, entry := range listedEntries {
		if entry.ID == timetableEntryID {
			foundHistory = entry.HasSubstitutionHistory
			break
		}
	}
	if !foundHistory { t.Fatal("expected timetable entry with substitution history to expose has_substitution_history=true") }

	if deleteErr := timetableRepo.DeleteTimetableEntry(ctx, actorPrincipalID, schoolID, yearID, timetableEntryID); !errors.Is(deleteErr, ErrTimetableHistoryProtected) {
		t.Fatalf("expected history-protected deletion error, got %v", deleteErr)
	}

	// Create a second period on the same cover date so the repository test
	// verifies actual page boundaries and deterministic period ordering.
	var secondTimetableEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,room,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,'Second room',$8,$8) RETURNING id`,schoolID,yearID,sectionID,subjectID,originalID,originalAssignmentID,secondPeriodID,originalID).Scan(&secondTimetableEntryID);err!=nil{t.Fatalf("create second-period timetable entry: %v",err)}
	var thirdPeriodID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,3,'Period 3',TIME '11:00',TIME '11:40') RETURNING id`,schoolID,yearID).Scan(&thirdPeriodID);err!=nil{t.Fatalf("create third timetable period: %v",err)}

	var fourthPeriodID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_periods(school_id,academic_year_id,period_number,name,starts_at,ends_at)
		VALUES($1,$2,4,'Period 4',TIME '12:00',TIME '12:40') RETURNING id`,schoolID,yearID).Scan(&fourthPeriodID);err!=nil{t.Fatalf("create fourth timetable period: %v",err)}

	// A future active substitution on either adjacent period protects its
	// identity/order; an unreferenced pair can be atomically swapped.
	if _, reorderErr := timetableRepo.ReorderTimetablePeriod(ctx,actorPrincipalID,schoolID,yearID,secondPeriodID,"up"); !errors.Is(reorderErr,ErrTimetableSubstitutionConflict) {
		t.Fatalf("expected active substitution to block period reorder, got %v",reorderErr)
	}
	reordered, reorderErr := timetableRepo.ReorderTimetablePeriod(ctx,actorPrincipalID,schoolID,yearID,thirdPeriodID,"down")
	if reorderErr != nil { t.Fatalf("atomically reorder unreferenced adjacent periods: %v",reorderErr) }
	periodNumbers := map[int64]int{}
	for _, period := range reordered { periodNumbers[period.ID] = period.PeriodNumber }
	if periodNumbers[thirdPeriodID] != 4 || periodNumbers[fourthPeriodID] != 3 {
		t.Fatalf("expected adjacent period numbers to swap atomically, got period3=%d period4=%d",periodNumbers[thirdPeriodID],periodNumbers[fourthPeriodID])
	}
	var secondSubstitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Second period cover',$5) RETURNING id`,schoolID,secondTimetableEntryID,secondPeriodID,coverDate,originalID,substituteID).Scan(&secondSubstitutionID);err!=nil{t.Fatalf("create second-period substitution: %v",err)}
	// Keep the alternate-assignment fixture on the following Monday so it
	// does not change the two-row pagination fixture for coverDate.
	alternateCoverDate := coverDateValue.AddDate(0, 0, 7).Format("2006-01-02")
	// A later assignment for the same teacher/scope can keep a future cover valid
	// after an older, non-overlapping assignment row is revoked.
	var alternateSectionID,alternateOriginalAssignmentID,expiredSubstituteAssignmentID,eligibleSubstituteAssignmentID,alternateTimetableEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name)
		VALUES($1,$2,$3,'C') RETURNING id`,schoolID,yearID,classID).Scan(&alternateSectionID);err!=nil{t.Fatalf("create alternate-assignment section: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,
		schoolID,yearID,alternateSectionID,subjectID,secondOriginalID,actorPrincipalID).Scan(&alternateOriginalAssignmentID);err!=nil{t.Fatalf("assign alternate-scope original teacher: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01',$7::date-1) RETURNING id`,
		schoolID,yearID,alternateSectionID,subjectID,substituteID,actorPrincipalID,alternateCoverDate).Scan(&expiredSubstituteAssignmentID);err!=nil{t.Fatalf("create expired substitute assignment: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,$7::date) RETURNING id`,
		schoolID,yearID,alternateSectionID,subjectID,substituteID,actorPrincipalID,alternateCoverDate).Scan(&eligibleSubstituteAssignmentID);err!=nil{t.Fatalf("create future eligible substitute assignment: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,
		schoolID,yearID,alternateSectionID,subjectID,secondOriginalID,alternateOriginalAssignmentID,secondPeriodID,actorPrincipalID).Scan(&alternateTimetableEntryID);err!=nil{t.Fatalf("create alternate-assignment timetable entry: %v",err)}
	var alternateSubstitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Alternate assignment coverage',$5) RETURNING id`,
		schoolID,alternateTimetableEntryID,secondPeriodID,alternateCoverDate,secondOriginalID,substituteID).Scan(&alternateSubstitutionID);err!=nil{t.Fatalf("create substitution backed by later eligible assignment: %v",err)}
	if _,err=tx.Exec(ctx,`UPDATE teacher_subject_assignments SET revoked_at=NOW() WHERE id=$1`,expiredSubstituteAssignmentID);err!=nil{
		t.Fatalf("revoke expired substitute assignment while later eligible assignment preserves future cover: %v",err)
	}
	var expiredRevoked,eligibleStillActive bool
	if err=tx.QueryRow(ctx,`SELECT old.revoked_at IS NOT NULL, later.revoked_at IS NULL
		FROM teacher_subject_assignments old
		JOIN teacher_subject_assignments later ON later.id=$2
		WHERE old.id=$1`,expiredSubstituteAssignmentID,eligibleSubstituteAssignmentID).Scan(&expiredRevoked,&eligibleStillActive);err!=nil{
		t.Fatalf("verify alternate assignment lifecycle state: %v",err)
	}
	if !expiredRevoked||!eligibleStillActive{t.Fatalf("alternate assignment state after revocation: old_revoked=%v later_active=%v",expiredRevoked,eligibleStillActive)}

	// Simulate pre-existing legacy assignments whose Staff Type was not
	// classified. The database boundary must reject any new substitute cover
	// when either side is no longer explicitly active Teaching staff.
	legacyCoverDate, parseErr := time.Parse("2006-01-02", coverDate)
	if parseErr != nil { t.Fatalf("parse substitution cover date: %v", parseErr) }
	legacyCoverDate = legacyCoverDate.AddDate(0, 0, 7)
	for _, fixture := range []struct{name string; principalID int64}{
		{"original", originalID},
		{"substitute", substituteID},
	} {
		legacyTypeTx, beginErr := tx.Begin(ctx)
		if beginErr != nil { t.Fatalf("begin legacy %s Staff Type guard savepoint: %v", fixture.name, beginErr) }
		if _, err = legacyTypeTx.Exec(ctx, `SET LOCAL session_replication_role = replica`); err != nil {
			_ = legacyTypeTx.Rollback(ctx)
			t.Fatalf("temporarily bypass profile trigger for legacy %s fixture: %v", fixture.name, err)
		}
		if _, err = legacyTypeTx.Exec(ctx, `UPDATE staff_profiles SET staff_type='non_teaching' WHERE principal_id=$1 AND school_id=$2`, fixture.principalID, schoolID); err != nil {
			_ = legacyTypeTx.Rollback(ctx)
			t.Fatalf("simulate legacy non-teaching %s profile: %v", fixture.name, err)
		}
		if _, err = legacyTypeTx.Exec(ctx, `SET LOCAL session_replication_role = origin`); err != nil {
			_ = legacyTypeTx.Rollback(ctx)
			t.Fatalf("restore profile triggers after legacy %s fixture: %v", fixture.name, err)
		}
		_, insertErr := legacyTypeTx.Exec(ctx, `INSERT INTO staff_substitutions
			(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
			VALUES($1,$2,$3,$4::date,$5,$6,'Must reject legacy Staff Type',$5)`,
			schoolID,timetableEntryID,periodID,legacyCoverDate.Format("2006-01-02"),originalID,substituteID)
		if insertErr == nil { _ = legacyTypeTx.Rollback(ctx); t.Fatalf("substitution accepted when %s profile was Non-teaching", fixture.name) }
		if rollbackErr := legacyTypeTx.Rollback(ctx); rollbackErr != nil { t.Fatalf("rollback legacy %s Staff Type fixture: %v", fixture.name, rollbackErr) }
	}

	// Exercise the production pagination query against the real PostgreSQL fixture.
	subRepo := &AcademicRepository{db: tx}

	// A School Admin with substitution permissions in this tenant must not
	// reuse those permissions by supplying a different school ID.
	foreignSchoolID := schoolID + 999999
	if _, crossErr := subRepo.CreateStaffSubstitution(ctx, actorPrincipalID, foreignSchoolID,
		timetableEntryID, originalID, substituteID, coverDate, nil, "cross-school create"); !errors.Is(crossErr, ErrStaffSubstitutionAccessDenied) {
		t.Fatalf("authorized home-school actor cross-school create error=%v; want access denied", crossErr)
	}
	if crossErr := subRepo.CancelStaffSubstitution(ctx, actorPrincipalID, foreignSchoolID, substitutionID); !errors.Is(crossErr, ErrStaffSubstitutionAccessDenied) {
		t.Fatalf("authorized home-school actor cross-school cancel error=%v; want access denied", crossErr)
	}
	if _, crossErr := subRepo.ListStaffSubstitutions(ctx, actorPrincipalID, foreignSchoolID, coverDate, coverDate, 0); !errors.Is(crossErr, ErrStaffSubstitutionAccessDenied) {
		t.Fatalf("authorized home-school actor cross-school list error=%v; want access denied", crossErr)
	}
	firstPage, pageErr := subRepo.ListStaffSubstitutionsPage(ctx, actorPrincipalID, schoolID, coverDate, coverDate, 0, 1, 1)
	if pageErr != nil { t.Fatalf("read first substitution page: %v", pageErr) }
	if firstPage.Total != 2 || len(firstPage.Items) != 1 || firstPage.Items[0].ID != substitutionID || firstPage.Items[0].PeriodNumber != 1 {
		t.Fatalf("first substitution page total=%d rows=%d; want first period row and total=2", firstPage.Total, len(firstPage.Items))
	}
	secondPage, pageErr := subRepo.ListStaffSubstitutionsPage(ctx, actorPrincipalID, schoolID, coverDate, coverDate, 0, 2, 1)
	if pageErr != nil { t.Fatalf("read second substitution page: %v", pageErr) }
	if secondPage.Total != 2 || len(secondPage.Items) != 1 || secondPage.Items[0].ID != secondSubstitutionID || secondPage.Items[0].PeriodNumber != 2 {
		t.Fatalf("second substitution page total=%d rows=%d; want second period row and total=2", secondPage.Total, len(secondPage.Items))
	}
	emptyPage, pageErr := subRepo.ListStaffSubstitutionsPage(ctx, actorPrincipalID, schoolID, coverDate, coverDate, 0, 3, 1)
	if pageErr != nil { t.Fatalf("read out-of-range substitution page: %v", pageErr) }
	if emptyPage.Total != 2 || len(emptyPage.Items) != 0 {
		t.Fatalf("out-of-range substitution page total=%d rows=%d; want total=2 rows=0", emptyPage.Total, len(emptyPage.Items))
	}
	filteredPage, pageErr := subRepo.ListStaffSubstitutionsPage(ctx, actorPrincipalID, schoolID, coverDate, coverDate, originalID, 1, 10)
	if pageErr != nil { t.Fatalf("read staff-filtered substitution page: %v", pageErr) }
	if filteredPage.Total != 2 || len(filteredPage.Items) != 2 {
		t.Fatalf("staff-filtered substitution page total=%d rows=%d; want total=2 rows=2", filteredPage.Total, len(filteredPage.Items))
	}
	if _, pageErr = subRepo.ListStaffSubstitutionsPage(ctx, actorPrincipalID, schoolID+999999, coverDate, coverDate, 0, 1, 10); pageErr == nil {
		t.Fatal("cross-school substitution pagination unexpectedly succeeded")
	}

	duplicate,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin duplicate savepoint: %v",err)}
	_,duplicateErr:=duplicate.Exec(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Duplicate cover',$5)`,schoolID,timetableEntryID,periodID,coverDate,originalID,substituteID)
	if rollbackErr:=duplicate.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback duplicate savepoint: %v",rollbackErr)}
	if duplicateErr==nil{t.Fatal("duplicate active cover for one timetable entry/date was accepted")}

	inactive,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin substitute employment guard savepoint: %v",err)}
	_,inactiveErr:=inactive.Exec(ctx,`UPDATE staff_profiles SET employment_status='inactive' WHERE principal_id=$1`,substituteID)
	if rollbackErr:=inactive.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback substitute employment savepoint: %v",rollbackErr)}
	if inactiveErr==nil{t.Fatal("substitute employment was deactivated while future coverage remained active")}

	disabled,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin substitute login guard savepoint: %v",err)}
	_,disabledErr:=disabled.Exec(ctx,`UPDATE auth_principals SET status='disabled' WHERE id=$1`,substituteID)
	if rollbackErr:=disabled.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback substitute login savepoint: %v",rollbackErr)}
	if disabledErr==nil{t.Fatal("substitute login was disabled while future coverage remained active")}

	// V112 specifically protects the legacy users.status login lifecycle.
	// Exercise that trigger separately from the auth_principals status guard
	// above so the school-local date check is behaviorally covered.
	legacyLoginDisable,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin legacy users.status login guard savepoint: %v",err)}
	_,legacyLoginDisableErr:=legacyLoginDisable.Exec(ctx,`UPDATE users SET status='disabled' WHERE id=$1`,substituteUserID)
	if rollbackErr:=legacyLoginDisable.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback legacy users.status login savepoint: %v",rollbackErr)}
	if legacyLoginDisableErr==nil{t.Fatal("legacy substitute users.status login was disabled while a future cover remained active")}

	reasonEdit,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin immutable reason savepoint: %v",err)}
	_,reasonErr:=reasonEdit.Exec(ctx,`UPDATE staff_substitutions SET reason='Changed reason' WHERE id=$1`,substitutionID)
	if rollbackErr:=reasonEdit.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback immutable reason savepoint: %v",rollbackErr)}
	if reasonErr==nil{t.Fatal("substitution reason was mutable after creation")}

	deleteHistory,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin immutable delete savepoint: %v",err)}
	_,deleteErr:=deleteHistory.Exec(ctx,`DELETE FROM staff_substitutions WHERE id=$1`,substitutionID)
	if rollbackErr:=deleteHistory.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback immutable delete savepoint: %v",rollbackErr)}
	if deleteErr==nil{t.Fatal("substitution history was deleted instead of cancelled")}

	revokeAssignment,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin assignment revocation guard savepoint: %v",err)}
	_,revokeErr:=revokeAssignment.Exec(ctx,`UPDATE teacher_subject_assignments SET revoked_at=NOW() WHERE id=$1`,substituteAssignmentID)
	if rollbackErr:=revokeAssignment.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback assignment revocation savepoint: %v",rollbackErr)}
	if revokeErr==nil{t.Fatal("substitute's matching assignment was revoked while future cover remained active")}

	update,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin recurring schedule guard savepoint: %v",err)}
	changedActiveRoom:="Changed while cover active"
	_,updateErr:=NewAcademicRepository(update).SaveTimetableEntry(ctx,actorPrincipalID,schoolID,timetableEntryID,yearID,sectionID,subjectID,originalID,originalAssignmentID,periodID,1,&changedActiveRoom)
	if rollbackErr:=update.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback schedule guard savepoint: %v",rollbackErr)}
	if !errors.Is(updateErr,ErrTimetableSubstitutionConflict){t.Fatalf("repository timetable update with current/future active substitution error=%v; want ErrTimetableSubstitutionConflict",updateErr)}
	activePeriodEdit,activePeriodErr:=NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,periodID,yearID,1,"Period 1","09:05","09:45",false)
	if activePeriodErr==nil { t.Fatalf("period timing update with current/future active substitution unexpectedly succeeded: %+v",activePeriodEdit) }
	if !errors.Is(activePeriodErr,ErrTimetableSubstitutionConflict) { t.Fatalf("period timing update with current/future active substitution error=%v; want ErrTimetableSubstitutionConflict",activePeriodErr) }
	if _, nameEditErr := NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,periodID,yearID,1,"Renamed Period 1","09:00","09:40",false); !errors.Is(nameEditErr,ErrTimetableSubstitutionConflict) {
		t.Fatalf("period name update with current/future active substitution error=%v; want ErrTimetableSubstitutionConflict",nameEditErr)
	}
	if _, numberEditErr := NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,periodID,yearID,4,"Period 1","09:00","09:40",false); !errors.Is(numberEditErr,ErrTimetableSubstitutionConflict) {
		t.Fatalf("period number update with current/future active substitution error=%v; want ErrTimetableSubstitutionConflict",numberEditErr)
	}

	var secondSectionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'B') RETURNING id`,schoolID,yearID,classID).Scan(&secondSectionID);err!=nil{t.Fatalf("create second section: %v",err)}
	var secondAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,secondSectionID,subjectID,substituteID,actorPrincipalID).Scan(&secondAssignmentID);err!=nil{t.Fatalf("assign substitute to second section: %v",err)}
	conflictSlot,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin conflicting recurring slot savepoint: %v",err)}
	_,slotErr:=conflictSlot.Exec(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8)`,schoolID,yearID,secondSectionID,subjectID,substituteID,secondAssignmentID,periodID,actorPrincipalID)
	if rollbackErr:=conflictSlot.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback conflicting timetable slot savepoint: %v",rollbackErr)}
	if slotErr==nil{t.Fatal("new recurring timetable slot conflicted with active dated substitution but was accepted")}

	// Force the assignment audit insert to fail and prove the repository transaction
	// does not leave an unaudited substitution row behind.
	var auditFailureAssignmentID,auditFailureEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6) RETURNING id`,schoolID,yearID,secondSectionID,subjectID,originalID,actorPrincipalID).Scan(&auditFailureAssignmentID);err!=nil{t.Fatalf("create original teacher assignment for audit rollback test: %v",err)}
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,2,$8,$8) RETURNING id`,schoolID,yearID,secondSectionID,subjectID,originalID,auditFailureAssignmentID,secondPeriodID,actorPrincipalID).Scan(&auditFailureEntryID);err!=nil{t.Fatalf("create second timetable entry for audit rollback test: %v",err)}
	auditDate,parseAuditDateErr:=time.Parse("2006-01-02",coverDate)
	if parseAuditDateErr!=nil{t.Fatalf("parse substitution cover date for audit rollback test: %v",parseAuditDateErr)}
	auditCoverDate:=auditDate.AddDate(0,0,1).Format("2006-01-02")
	if _,err=tx.Exec(ctx,`CREATE OR REPLACE FUNCTION public.test_staff_substitution_assign_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $audit$ BEGIN IF NEW.action='staff.substitution.assigned' THEN RAISE EXCEPTION 'forced substitution assignment audit failure'; END IF; RETURN NEW; END $audit$`);err!=nil{t.Fatalf("create assignment audit failure function: %v",err)}
	if _,err=tx.Exec(ctx,`CREATE TRIGGER trg_test_staff_substitution_assign_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_substitution_assign_audit_failure()`);err!=nil{t.Fatalf("create assignment audit failure trigger: %v",err)}
	_,createAuditErr:=(&AcademicRepository{db:tx}).CreateStaffSubstitution(ctx,actorPrincipalID,schoolID,auditFailureEntryID,originalID,substituteID,auditCoverDate,nil,"Audit rollback test")
	if createAuditErr==nil{t.Fatal("substitution creation unexpectedly succeeded when assignment audit insert failed")}
	var unauditedRows int
	if err=tx.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date AND status='active'`,schoolID,auditFailureEntryID,coverDate).Scan(&unauditedRows);err!=nil{t.Fatalf("count substitution rows after assignment audit failure: %v",err)}
	if unauditedRows!=0{t.Fatalf("assignment audit failure left %d substitution rows; want 0",unauditedRows)}
	if _,err=tx.Exec(ctx,`DROP TRIGGER IF EXISTS trg_test_staff_substitution_assign_audit_failure ON public.audit_events`);err!=nil{t.Fatalf("drop assignment audit failure trigger: %v",err)}
	if _,err=tx.Exec(ctx,`DROP FUNCTION IF EXISTS public.test_staff_substitution_assign_audit_failure()`);err!=nil{t.Fatalf("drop assignment audit failure function: %v",err)}

	// Cancellation is equally atomic: an audit failure must leave the cover active.
	if _,err=tx.Exec(ctx,`CREATE OR REPLACE FUNCTION public.test_staff_substitution_cancel_audit_failure() RETURNS trigger LANGUAGE plpgsql AS $audit$ BEGIN IF NEW.action='staff.substitution.cancelled' THEN RAISE EXCEPTION 'forced substitution cancellation audit failure'; END IF; RETURN NEW; END $audit$`);err!=nil{t.Fatalf("create cancellation audit failure function: %v",err)}
	if _,err=tx.Exec(ctx,`CREATE TRIGGER trg_test_staff_substitution_cancel_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_substitution_cancel_audit_failure()`);err!=nil{t.Fatalf("create cancellation audit failure trigger: %v",err)}
	cancelAuditErr:=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,substitutionID)
	if cancelAuditErr==nil{t.Fatal("substitution cancellation unexpectedly succeeded when audit insert failed")}
	var activeAfterAuditFailure int
	if err=tx.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND id=$2 AND status='active'`,schoolID,substitutionID).Scan(&activeAfterAuditFailure);err!=nil{t.Fatalf("read substitution after cancellation audit failure: %v",err)}
	if activeAfterAuditFailure!=1{t.Fatalf("cancellation audit failure left active row count=%d; want 1",activeAfterAuditFailure)}
	if _,err=tx.Exec(ctx,`DROP TRIGGER IF EXISTS trg_test_staff_substitution_cancel_audit_failure ON public.audit_events`);err!=nil{t.Fatalf("drop cancellation audit failure trigger: %v",err)}
	if _,err=tx.Exec(ctx,`DROP FUNCTION IF EXISTS public.test_staff_substitution_cancel_audit_failure()`);err!=nil{t.Fatalf("drop cancellation audit failure function: %v",err)}

	// Exercise the production cancellation workflow, including its atomic audit write.
	// Cancellation audit rows intentionally omit teacher IDs from metadata.
	if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,substitutionID);err!=nil{t.Fatalf("cancel dated substitution through repository workflow: %v",err)}
	if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,secondSubstitutionID);err!=nil{t.Fatalf("cancel second-period pagination fixture substitution: %v",err)}
	historyRepo:=NewUserRepository(tx)
	for _,teacherID:=range []int64{originalID,substituteID}{
		history,historyErr:=historyRepo.ListStaffAuditEvents(ctx,actorPrincipalID,schoolID,teacherID,StaffAuditEventFilter{Limit:100,Offset:0})
		if historyErr!=nil{t.Fatalf("list substitution history for teacher %d: %v",teacherID,historyErr)}
		foundCancellation:=false
		for _,event:=range history.Events{if event.Action=="staff.substitution.cancelled"{foundCancellation=true;break}}
		if !foundCancellation{t.Fatalf("staff history for teacher %d omitted cancellation resolved through substitution resource ID",teacherID)}
	}
	cancelledReason,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin cancelled history guard savepoint: %v",err)}
	_,cancelledReasonErr:=cancelledReason.Exec(ctx,`UPDATE staff_substitutions SET reason='Changed after cancellation' WHERE id=$1`,substitutionID)
	if rollbackErr:=cancelledReason.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback cancelled history guard savepoint: %v",rollbackErr)}
	if cancelledReasonErr==nil{t.Fatal("cancelled substitution history was mutable")}
	cancelledHistoryRoom:="Changed room"
	if _,err=NewAcademicRepository(tx).SaveTimetableEntry(ctx,actorPrincipalID,schoolID,timetableEntryID,yearID,sectionID,subjectID,originalID,originalAssignmentID,thirdPeriodID,1,&cancelledHistoryRoom);err!=nil{t.Fatalf("recurring timetable entry should be editable after substitution cancellation: %v",err)}
	if _,periodEditErr:=NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,periodID,yearID,5,"Period 1 Updated","09:05","09:45",false);periodEditErr!=nil { t.Fatalf("period name, number and timing update should be allowed after dated substitutions are cancelled: %v",periodEditErr) }
	if _,breakErr:=NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,thirdPeriodID,yearID,3,"Period 3 Updated","10:05","10:45",true);!errors.Is(breakErr,ErrTimetablePeriodInUse) { t.Fatalf("period with recurring entries converted to break error=%v; want ErrTimetablePeriodInUse",breakErr) }
	var snapshotRoom,snapshotClass,snapshotSection,snapshotSubject,snapshotPeriod,snapshotOriginal,snapshotSubstitute,snapshotStartsAt,snapshotEndsAt string
	if err=tx.QueryRow(ctx,`SELECT room_snapshot,class_name_snapshot,section_name_snapshot,subject_name_snapshot,period_name_snapshot,original_teacher_name_snapshot,substitute_teacher_name_snapshot,to_char(period_starts_at_snapshot,'HH24:MI'),to_char(period_ends_at_snapshot,'HH24:MI')
		FROM staff_substitutions WHERE id=$1`,substitutionID).Scan(&snapshotRoom,&snapshotClass,&snapshotSection,&snapshotSubject,&snapshotPeriod,&snapshotOriginal,&snapshotSubstitute,&snapshotStartsAt,&snapshotEndsAt);err!=nil{t.Fatalf("read immutable substitution snapshots: %v",err)}
	if snapshotRoom!="Original room"||snapshotClass==""||snapshotSection!="A"||snapshotSubject==""||snapshotPeriod!="Period 1"||snapshotOriginal!="Original Teacher"||snapshotSubstitute!="Substitute Teacher"||snapshotStartsAt!="09:00"||snapshotEndsAt!="09:40"{
		t.Fatalf("period edit changed historical substitution snapshots: room=%q class=%q section=%q subject=%q period=%q times=%s-%s original=%q substitute=%q",snapshotRoom,snapshotClass,snapshotSection,snapshotSubject,snapshotPeriod,snapshotStartsAt,snapshotEndsAt,snapshotOriginal,snapshotSubstitute)
	}
	var retained int
	if err=tx.QueryRow(ctx,`SELECT count(*) FROM staff_substitutions WHERE id=$1 AND status='cancelled'`,substitutionID).Scan(&retained);err!=nil||retained!=1{t.Fatalf("cancelled substitution history was not retained: count=%d err=%v",retained,err)}
	var secondEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,schoolID,yearID,secondSectionID,subjectID,substituteID,secondAssignmentID,periodID,actorPrincipalID).Scan(&secondEntryID);err!=nil{t.Fatalf("teacher schedule should be allowed after substitution cancellation: %v",err)}
	var secondOriginalAssignmentID int64
	if err=tx.QueryRow(ctx,`INSERT INTO teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from)
		VALUES($1,$2,$3,$4,$5,$6,DATE '2026-04-01') RETURNING id`,schoolID,yearID,secondSectionID,subjectID,secondOriginalID,actorPrincipalID).Scan(&secondOriginalAssignmentID);err!=nil{t.Fatalf("assign original teacher to second section: %v",err)}
	var pastEntryID int64
	if err=tx.QueryRow(ctx,`INSERT INTO timetable_entries(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,teacher_subject_assignment_id,period_id,day_of_week,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,$3,$4,$5,$6,$7,1,$8,$8) RETURNING id`,schoolID,yearID,secondSectionID,subjectID,secondOriginalID,secondOriginalAssignmentID,fourthPeriodID,actorPrincipalID).Scan(&pastEntryID);err!=nil{t.Fatalf("create original teacher's third-period timetable entry: %v",err)}
	var pastSubstitutionID int64
	err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$6::date,$4,$5,'Completed cover history',$4) RETURNING id`,
		schoolID,pastEntryID,fourthPeriodID,secondOriginalID,substituteID,pastCoverDate).Scan(&pastSubstitutionID)
	if err!=nil{t.Fatalf("create past dated substitution history: %v",err)}
	if cancelErr:=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,pastSubstitutionID);!errors.Is(cancelErr,ErrStaffSubstitutionNotCancellable){
		t.Fatalf("completed substitution cancellation error=%v want ErrStaffSubstitutionNotCancellable",cancelErr)
	}
	var pastStatus string
	if err=tx.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1 AND school_id=$2`,pastSubstitutionID,schoolID).Scan(&pastStatus);err!=nil||pastStatus!="active"{
		t.Fatalf("completed substitution history status=%q err=%v; want active and retained",pastStatus,err)
	}
	pastHistoryRoom:="Updated after completed cover"
	if _,err=NewAcademicRepository(tx).SaveTimetableEntry(ctx,actorPrincipalID,schoolID,pastEntryID,yearID,secondSectionID,subjectID,secondOriginalID,secondOriginalAssignmentID,fourthPeriodID,1,&pastHistoryRoom);err!=nil{t.Fatalf("completed cover history should not block repository timetable updates: %v",err)}
	if _,periodEditErr:=NewAcademicRepository(tx).SaveTimetablePeriod(ctx,actorPrincipalID,schoolID,fourthPeriodID,yearID,6,"Period 6 Updated","12:05","12:45",false);periodEditErr!=nil { t.Fatalf("period name, number and timing update should be allowed when only past completed substitution history exists: %v",periodEditErr) }
	var pastSnapshotPeriod,pastSnapshotStartsAt,pastSnapshotEndsAt string
	if err=tx.QueryRow(ctx,`SELECT period_name_snapshot,to_char(period_starts_at_snapshot,'HH24:MI'),to_char(period_ends_at_snapshot,'HH24:MI') FROM staff_substitutions WHERE id=$1`,pastSubstitutionID).Scan(&pastSnapshotPeriod,&pastSnapshotStartsAt,&pastSnapshotEndsAt);err!=nil { t.Fatalf("read completed substitution period snapshots after period edit: %v",err) }
	if pastSnapshotPeriod!="Period 4"||pastSnapshotStartsAt!="12:00"||pastSnapshotEndsAt!="12:40" { t.Fatalf("past substitution period snapshots changed after recurring period edit: name=%q times=%s-%s",pastSnapshotPeriod,pastSnapshotStartsAt,pastSnapshotEndsAt) }
	pastDelete,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin past timetable history delete savepoint: %v",err)}
	_,pastDeleteErr:=pastDelete.Exec(ctx,`DELETE FROM timetable_entries WHERE id=$1`,pastEntryID)
	if rollbackErr:=pastDelete.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback past timetable history delete savepoint: %v",rollbackErr)}
	if pastDeleteErr==nil{t.Fatal("completed substitution history must still prevent hard deletion of its timetable entry")}

	// A substitute cannot receive approved leave while an active cover is
	// scheduled, and an approved leave cannot be bypassed by creating cover
	// afterwards. The two paths share the principal lifecycle advisory lock.
	var leaveTypeID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_leave_types
		(school_id,name,is_paid,requires_approval,is_active,created_by_principal_id,updated_by_principal_id)
		VALUES($1,$2,TRUE,TRUE,TRUE,$3,$3) RETURNING id`,
		schoolID,fmt.Sprintf("Substitution conflict leave %d",suffix),actorPrincipalID).Scan(&leaveTypeID);err!=nil{
		t.Fatalf("create leave type for substitution overlap checks: %v",err)
	}
	activeCoverDate,activeDateErr:=time.Parse("2006-01-02",coverDate)
	if activeDateErr!=nil{t.Fatalf("parse active cover date: %v",activeDateErr)}
	activeCoverDateValue:=activeCoverDate.AddDate(0,0,14).Format("2006-01-02")
	var activeOverlapSubstitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Active coverage for leave approval guard',$5) RETURNING id`,
		schoolID,pastEntryID,fourthPeriodID,activeCoverDateValue,secondOriginalID,substituteID).Scan(&activeOverlapSubstitutionID);err!=nil{
		t.Fatalf("create active substitution for leave approval overlap: %v",err)
	}
	var pendingLeaveID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests
		(school_id,staff_principal_id,leave_type_id,start_date,end_date,duration_type,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$4::date,'full_day','Leave overlaps substitute coverage',$5) RETURNING id`,
		schoolID,substituteID,leaveTypeID,activeCoverDateValue,actorPrincipalID).Scan(&pendingLeaveID);err!=nil{
		t.Fatalf("create pending leave overlapping active substitute coverage: %v",err)
	}
	approveOverlap,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin leave approval overlap savepoint: %v",err)}
	_,approvalOverlapErr:=approveOverlap.Exec(ctx,`UPDATE staff_leave_requests
		SET status='approved',decided_by_principal_id=$2,decided_at=NOW()
		WHERE id=$1 AND school_id=$3`,pendingLeaveID,actorPrincipalID,schoolID)
	if rollbackErr:=approveOverlap.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback conflicting leave approval savepoint: %v",rollbackErr)}
	if approvalOverlapErr==nil{t.Fatal("leave approval overlapped active substitute coverage")}
	var pendingStatus string
	if err=tx.QueryRow(ctx,`SELECT status FROM staff_leave_requests WHERE id=$1 AND school_id=$2`,pendingLeaveID,schoolID).Scan(&pendingStatus);err!=nil{
		t.Fatalf("read leave status after blocked approval: %v",err)
	}
	if pendingStatus!="pending"{t.Fatalf("blocked leave approval changed status to %q; want pending",pendingStatus)}

	nextCoverDate,parseErr:=time.Parse("2006-01-02",coverDate)
	if parseErr!=nil{t.Fatalf("parse cover date for reverse overlap test: %v",parseErr)}
	nextCoverDateValue:=nextCoverDate.AddDate(0,0,21).Format("2006-01-02")
	var approvedLeaveID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests
		(school_id,staff_principal_id,leave_type_id,start_date,end_date,duration_type,reason,status,decided_by_principal_id,decided_at,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$4::date,'full_day','Approved leave before substitute assignment','approved',$5,NOW(),$5)
		RETURNING id`,schoolID,substituteID,leaveTypeID,nextCoverDateValue,actorPrincipalID).Scan(&approvedLeaveID);err!=nil{
		t.Fatalf("create approved leave before substitute assignment: %v",err)
	}
	approvedLeaveCandidates,candidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,nextCoverDateValue)
	if candidateErr!=nil{t.Fatalf("list candidates during approved substitute leave: %v",candidateErr)}
	for _,candidate:=range approvedLeaveCandidates {
		if candidate.PrincipalID==substituteID {
			t.Fatalf("teacher with approved leave must not appear as an eligible substitute: %+v",candidate)
		}
	}

	// Partial cancellation releases only the cancelled suffix. Candidate
	// lookup must use effective_end_date, matching the database guard.
	partialLeaveStart := nextCoverDate.AddDate(0, 0, 28).Format("2006-01-02")
	partialLeaveEnd := nextCoverDate.AddDate(0, 0, 42).Format("2006-01-02")
	partialLeaveReleaseDate := partialLeaveEnd
	var partialLeaveID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests
		(school_id,staff_principal_id,leave_type_id,start_date,end_date,duration_type,reason,status,decided_by_principal_id,decided_at,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5::date,'full_day','Partially cancelled approved leave','approved',$6,NOW(),$6)
		RETURNING id`,schoolID,substituteID,leaveTypeID,partialLeaveStart,partialLeaveEnd,actorPrincipalID).Scan(&partialLeaveID);err!=nil{
		t.Fatalf("create approved leave for partial-cancellation candidate test: %v",err)
	}
	partialLeaveCancelledStart := nextCoverDate.AddDate(0, 0, 35).Format("2006-01-02")
	if _,err=tx.Exec(ctx,`UPDATE staff_leave_requests
		SET cancelled_start_date=$2::date,cancelled_end_date=end_date,
		    cancellation_reason='Release the remaining approved leave dates',
		    cancelled_by_principal_id=$3,cancelled_at=NOW()
		WHERE id=$1 AND school_id=$4`,partialLeaveID,partialLeaveCancelledStart,actorPrincipalID,schoolID);err!=nil{
		t.Fatalf("partially cancel approved leave suffix: %v",err)
	}
	var effectiveLeaveEnd string
	if err=tx.QueryRow(ctx,`SELECT effective_end_date::text FROM staff_leave_requests WHERE id=$1`,partialLeaveID).Scan(&effectiveLeaveEnd);err!=nil{
		t.Fatalf("read effective end date after partial cancellation: %v",err)
	}
	if effectiveLeaveEnd>=partialLeaveReleaseDate{t.Fatalf("partial cancellation did not release suffix: effective_end_date=%s released_date=%s",effectiveLeaveEnd,partialLeaveReleaseDate)}
	partialLeaveCandidates,candidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,0,partialLeaveReleaseDate)
	if candidateErr!=nil{t.Fatalf("list candidates on partially cancelled leave suffix: %v",candidateErr)}
	foundReleasedTeacher:=false
	for _,candidate:=range partialLeaveCandidates{if candidate.PrincipalID==substituteID{foundReleasedTeacher=true}}
	if !foundReleasedTeacher{t.Fatalf("teacher should be eligible on released partial-cancellation suffix date: %+v",partialLeaveCandidates)}
	var partialLeaveReleaseSubstitutionID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Cover on released partial-leave date',$5)
		RETURNING id`,
		schoolID,timetableEntryID,thirdPeriodID,partialLeaveReleaseDate,originalID,substituteID).Scan(&partialLeaveReleaseSubstitutionID);err!=nil{
		t.Fatalf("database guard should allow substitution on released partial-leave date: %v",err)
	}
	if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,partialLeaveReleaseSubstitutionID);err!=nil{
		t.Fatalf("cancel partial-leave released-date substitution fixture: %v",err)
	}

	// The optional original-teacher leave reference must also respect the
	// effective end date after partial cancellation, not immutable end_date.
	originalLeaveStart:=coverDateValue.AddDate(0,0,-7).Format("2006-01-02")
	originalLeaveEnd:=coverDateValue.AddDate(0,0,7).Format("2006-01-02")
	var originalPartialLeaveID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_leave_requests
		(school_id,staff_principal_id,leave_type_id,start_date,end_date,duration_type,reason,status,decided_by_principal_id,decided_at,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5::date,'full_day','Original teacher leave partially cancelled','approved',$6,NOW(),$6)
		RETURNING id`,schoolID,originalID,leaveTypeID,originalLeaveStart,originalLeaveEnd,actorPrincipalID).Scan(&originalPartialLeaveID);err!=nil{
		t.Fatalf("create original-teacher approved leave for substitution reference test: %v",err)
	}
	if _,err=tx.Exec(ctx,`UPDATE staff_leave_requests
		SET cancelled_start_date=$2::date,cancelled_end_date=end_date,
		    cancellation_reason='Release substitution cover date',cancelled_by_principal_id=$3,cancelled_at=NOW()
		WHERE id=$1 AND school_id=$4`,originalPartialLeaveID,coverDate,actorPrincipalID,schoolID);err!=nil{
		t.Fatalf("partially cancel original-teacher leave from cover date: %v",err)
	}
	var originalEffectiveLeaveEnd string
	if err=tx.QueryRow(ctx,"SELECT effective_end_date::text FROM staff_leave_requests WHERE id=$1",originalPartialLeaveID).Scan(&originalEffectiveLeaveEnd);err!=nil{t.Fatalf("read original-teacher effective leave end: %v",err)}
	if originalEffectiveLeaveEnd>=coverDate{t.Fatalf("original-teacher leave cancellation did not release cover date: effective_end_date=%s cover_date=%s",originalEffectiveLeaveEnd,coverDate)}
	invalidOriginalLeaveLink,linkSavepointErr:=tx.Begin(ctx)
	if linkSavepointErr!=nil{t.Fatalf("begin released-date leave-link savepoint: %v",linkSavepointErr)}
	_,invalidOriginalLeaveLinkErr:=invalidOriginalLeaveLink.Exec(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,approved_leave_request_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,$7,'Must reject partially cancelled original leave link',$5)`,schoolID,timetableEntryID,thirdPeriodID,coverDate,originalID,substituteID,originalPartialLeaveID)
	if rollbackErr:=invalidOriginalLeaveLink.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback released-date leave-link savepoint: %v",rollbackErr)}
	if invalidOriginalLeaveLinkErr==nil{t.Fatal("database accepted an original-teacher leave reference on a date released by partial cancellation")}
	retainedOriginalLeaveDate:=coverDateValue.AddDate(0,0,-7).Format("2006-01-02")
	validOriginalLeaveLink,validLinkSavepointErr:=tx.Begin(ctx)
	if validLinkSavepointErr!=nil{t.Fatalf("begin retained-date leave-link savepoint: %v",validLinkSavepointErr)}
	if _,err=validOriginalLeaveLink.Exec(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,approved_leave_request_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,$7,'Retained original leave date remains linkable',$5)`,schoolID,timetableEntryID,thirdPeriodID,retainedOriginalLeaveDate,originalID,substituteID,originalPartialLeaveID);err!=nil{
		_ = validOriginalLeaveLink.Rollback(ctx)
		t.Fatalf("database should allow original-teacher leave reference on retained approved date: %v",err)
	}
	if err=validOriginalLeaveLink.Rollback(ctx);err!=nil{t.Fatalf("rollback retained-date leave-link savepoint: %v",err)}

	assignDuringLeave,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin assignment overlap savepoint: %v",err)}
	_,assignmentOverlapErr:=assignDuringLeave.Exec(ctx,`INSERT INTO staff_substitutions
		(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Must reject approved substitute leave',$5)`,
		schoolID,timetableEntryID,thirdPeriodID,nextCoverDateValue,originalID,substituteID)
	if rollbackErr:=assignDuringLeave.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback substitution during approved leave savepoint: %v",rollbackErr)}
	if assignmentOverlapErr==nil{t.Fatal("substitute assignment was created during approved leave")}
if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,activeOverlapSubstitutionID);err!=nil{t.Fatalf("cancel active leave-overlap fixture substitution: %v",err)}
	if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,alternateSubstitutionID);err!=nil{t.Fatalf("cancel active alternate-assignment fixture substitution: %v",err)}

	// Replacement candidate lookup excludes only the source cover and its current substitute.
	replacementDate:=coverDateValue.AddDate(0,0,7).Format("2006-01-02")
	var replacementOldID int64
	if err=tx.QueryRow(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$4::date,$5,$6,'Initial replacement fixture',$5) RETURNING id`,schoolID,timetableEntryID,thirdPeriodID,replacementDate,originalID,substituteID).Scan(&replacementOldID);err!=nil{t.Fatalf("create replacement source cover: %v",err)}
	replacementCandidates,candidateErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,replacementOldID,replacementDate)
	if candidateErr!=nil{t.Fatalf("list candidates excluding replacement source: %v",candidateErr)}
	if len(replacementCandidates)!=1||replacementCandidates[0].PrincipalID!=secondOriginalID{t.Fatalf("replacement lookup should expose the other eligible teacher only: %+v",replacementCandidates)}
	_,invalidExcludeErr:=candidateRepo.ListStaffSubstitutionCandidates(ctx,actorPrincipalID,schoolID,timetableEntryID,999999999,replacementDate)
	if !errors.Is(invalidExcludeErr,ErrStaffSubstitutionNotFound){t.Fatalf("candidate lookup with a source cover from another lesson or missing ID error=%v; want ErrStaffSubstitutionNotFound",invalidExcludeErr)}
	replacementItem,replaceErr:=(&AcademicRepository{db:tx}).ReplaceStaffSubstitution(ctx,actorPrincipalID,schoolID,replacementOldID,secondOriginalID,"Teacher workload reassignment")
	if replaceErr!=nil{t.Fatalf("replace staff substitution atomically: %v",replaceErr)}
	if replacementItem==nil||replacementItem.Status!="active"||replacementItem.SubstituteTeacherPrincipalID!=secondOriginalID||replacementItem.CoverDate!=replacementDate{t.Fatalf("unexpected replacement result: %+v",replacementItem)}
	var replacedSourceStatus string
	if err=tx.QueryRow(ctx,`SELECT status FROM staff_substitutions WHERE id=$1`,replacementOldID).Scan(&replacedSourceStatus);err!=nil{t.Fatalf("read replaced source status: %v",err)}
	if replacedSourceStatus!="cancelled"{t.Fatalf("replacement source status=%q; want cancelled",replacedSourceStatus)}

	// A failure in the second audit insert must roll back the cancellation too.
	if _,err=tx.Exec(ctx,"CREATE OR REPLACE FUNCTION public.test_staff_substitution_replace_audit_failure() RETURNS trigger LANGUAGE plpgsql AS 'BEGIN IF NEW.action = ''staff.substitution.assigned'' THEN RAISE EXCEPTION ''forced replacement audit failure''; END IF; RETURN NEW; END'");err!=nil{t.Fatalf("create replacement audit failure function: %v",err)}
	if _,err=tx.Exec(ctx,"CREATE TRIGGER trg_test_staff_substitution_replace_audit_failure BEFORE INSERT ON public.audit_events FOR EACH ROW EXECUTE FUNCTION public.test_staff_substitution_replace_audit_failure()");err!=nil{t.Fatalf("create replacement audit failure trigger: %v",err)}
	_,replacementAuditErr:=(&AcademicRepository{db:tx}).ReplaceStaffSubstitution(ctx,actorPrincipalID,schoolID,replacementItem.ID,substituteID,"Audit rollback replacement")
	if replacementAuditErr==nil{t.Fatal("replacement unexpectedly succeeded when its assignment audit insert failed")}
	var activeReplacementRows int
	if err=tx.QueryRow(ctx,"SELECT count(*) FROM staff_substitutions WHERE school_id=$1 AND id=$2 AND status='active'",schoolID,replacementItem.ID).Scan(&activeReplacementRows);err!=nil{t.Fatalf("read replacement after audit failure: %v",err)}
	if activeReplacementRows!=1{t.Fatalf("replacement audit failure left active row count=%d; want 1",activeReplacementRows)}
	if _,err=tx.Exec(ctx,"DROP TRIGGER IF EXISTS trg_test_staff_substitution_replace_audit_failure ON public.audit_events");err!=nil{t.Fatalf("drop replacement audit failure trigger: %v",err)}
	if _,err=tx.Exec(ctx,"DROP FUNCTION IF EXISTS public.test_staff_substitution_replace_audit_failure()");err!=nil{t.Fatalf("drop replacement audit failure function: %v",err)}
	if err=(&AcademicRepository{db:tx}).CancelStaffSubstitution(ctx,actorPrincipalID,schoolID,replacementItem.ID);err!=nil{t.Fatalf("cancel replacement fixture after assertions: %v",err)}


	if _,err=tx.Exec(ctx,`UPDATE auth_principals SET status='disabled' WHERE id=$1`,substituteID);err!=nil{t.Fatalf("disable canonical substitute principal after completed cover: %v",err)}
	canonicalStatus,err:=tx.Begin(ctx);if err!=nil{t.Fatalf("begin canonical principal validation savepoint: %v",err)}
	_,canonicalStatusErr:=canonicalStatus.Exec(ctx,`INSERT INTO staff_substitutions(school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
		VALUES($1,$2,$3,$6::date,$4,$5,'Disabled principal must not be assignable',$4)`,schoolID,pastEntryID,fourthPeriodID,originalID,substituteID,coverDate)
	if rollbackErr:=canonicalStatus.Rollback(ctx);rollbackErr!=nil{t.Fatalf("rollback canonical principal validation savepoint: %v",rollbackErr)}
	if canonicalStatusErr==nil{t.Fatal("disabled canonical auth principal was accepted as a substitute while legacy users.status remained active")}
}
