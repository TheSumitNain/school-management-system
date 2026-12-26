package repository

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func timetableVersionTestDate(value string) *string { return &value }

func createAutoPublishVersionForScheduleIntegration(t *testing.T, fixture *staffLeaveIntegrationFixture, name, startDate, endDate string) int64 {
	t.Helper()
	tx, err := fixture.pool.Begin(fixture.ctx)
	if err != nil { t.Fatalf("begin direct auto-publish fixture: %v", err) }
	defer func() { _ = tx.Rollback(fixture.ctx) }()
	if err := lockAcademicScheduleWrite(fixture.ctx, tx, fixture.schoolID); err != nil {
		t.Fatalf("lock school schedule for direct auto-publish fixture: %v", err)
	}
	var versionID int64
	err = tx.QueryRow(fixture.ctx, `
		SELECT id FROM public.create_timetable_version_draft(
			$1,$2,$3,$4,$5,$6,$7,$8,$9,$10::date,$11::date,$12
		)
	`, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID,
		"school_default", nil, "all_week", 127, 0, name, startDate, endDate, true).Scan(&versionID)
	if err != nil { t.Fatalf("create direct auto-publish fixture: %v", err) }
	if err := tx.Commit(fixture.ctx); err != nil { t.Fatalf("commit direct auto-publish fixture: %v", err) }
	return versionID
}


func TestTimetableVersionDraftMetadataCreateListAndRevisionPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	first, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Regular",
	StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil { t.Fatalf("create first school-default version: %v", err) }
	if first.StartDate == nil || *first.StartDate != "2026-01-01" || first.EndDate == nil || *first.EndDate != "2026-12-31" || first.AutoPublish {
		t.Fatalf("configured date metadata was not persisted: %+v", first)
	}
	if first.RevisionNumber != 1 || first.Status != "draft" || first.ScopeType != "school_default" || first.WeekdayMask != 127 {
		t.Fatalf("unexpected first version metadata: %+v", first)
	}

	updated, err := repo.UpdateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, first.ID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Regular updated",
		StartDate: timetableVersionTestDate("2026-01-01"),
		EndDate: timetableVersionTestDate("2026-12-31"),
		AutoPublish: false,
	})
	if err != nil { t.Fatalf("update school-default draft through runtime connection: %v", err) }
	if updated.ID != first.ID || updated.Name != "Regular updated" {
		t.Fatalf("updated draft id=%d name=%q, want id=%d name=Regular updated", updated.ID, updated.Name, first.ID)
	}

	second, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 5,
		Name: "Regular revised",
	StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil { t.Fatalf("create second school-default version: %v", err) }
	if second.RevisionNumber != 2 {
		t.Fatalf("second revision=%d, want 2", second.RevisionNumber)
	}

	items, err := repo.ListTimetableVersions(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID)
	if err != nil { t.Fatalf("list timetable versions: %v", err) }
	if len(items) != 2 { t.Fatalf("version list returned %d rows, want 2", len(items)) }
	seen := map[int64]bool{}
	for _, item := range items { seen[item.ID] = true }
	if !seen[first.ID] || !seen[second.ID] {
		t.Fatalf("version list omitted created versions: %+v", items)
	}

	var auditCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.audit_events
		WHERE school_id=$1 AND actor_principal_id=$2
		  AND action='school.timetable.version.created'
		  AND resource_type='timetable_version'`,
		fixture.schoolID, fixture.adminPrincipalID).Scan(&auditCount); err != nil {
		t.Fatalf("count timetable version creation audits: %v", err)
	}
	if auditCount != 2 { t.Fatalf("version creation audit count=%d, want 2", auditCount) }
}

func TestTimetableVersionCreateRejectsInvalidScopeAndWeekdayMask(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	var startDate,endDate string
	if err:=fixture.pool.QueryRow(fixture.ctx,`
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&startDate,&endDate);err!=nil {
		t.Fatalf("load scope validation date range: %v",err)
	}
	sectionID := int64(10)
	cases := []CreateTimetableVersionInput{
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", SectionID:&sectionID, DayScopeType:"all_week", WeekdayMask:127, Name:"Invalid default"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"section_override", DayScopeType:"all_week", WeekdayMask:127, Name:"Missing section"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", DayScopeType:"selected_weekdays", WeekdayMask:127, Name:"Invalid all-days mask"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", DayScopeType:"selected_weekdays", WeekdayMask:0, Name:"Empty weekday mask"},
	}
	for i,input := range cases {
		input.StartDate=&startDate
		input.EndDate=&endDate
		if _,err:=repo.CreateTimetableVersion(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,input);!errors.Is(err,ErrTimetableScopeUnsupported) {
			t.Fatalf("unsupported scope case %d error=%v, want ErrTimetableScopeUnsupported",i+1,err)
		}
	}
}


func TestTimetableVersionCreateInitializesSchoolWideSevenDayReviewCalendarPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	allWeek, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "All week review",
	StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil {
		t.Fatalf("create all-week version: %v", err)
	}
	var needsReview, outsideScope int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FILTER (WHERE day_state='needs_review'),
		       count(*) FILTER (WHERE day_state='out_of_scope')
		  FROM public.timetable_version_weekdays
		 WHERE school_id=$1 AND academic_year_id=$2 AND timetable_version_id=$3`,
		fixture.schoolID, fixture.academicYearID, allWeek.ID).Scan(&needsReview, &outsideScope); err != nil {
		t.Fatalf("count all-week initial weekday states: %v", err)
	}
	if needsReview != 7 || outsideScope != 0 {
		t.Fatalf("all-week initial calendar needs_review=%d out_of_scope=%d, want 7 and 0", needsReview, outsideScope)
	}
}

func TestTimetableVersionWeekdayBatchIsAtomicPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	var yearStart, yearEnd string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID).Scan(&yearStart, &yearEnd); err != nil {
		t.Fatalf("load weekday test academic-year bounds: %v", err)
	}
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Atomic weekday calendar",
		StartDate: &yearStart, EndDate: &yearEnd, AutoPublish: false,
	})
	if err != nil { t.Fatalf("create weekday test version: %v", err) }
	timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, "Regular timings", 1)
	if err != nil { t.Fatalf("create weekday timing set: %v", err) }

	updates := make([]TimetableVersionWeekdayUpdate, 7)
	for day := 1; day <= 7; day++ {
		updates[day-1] = TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "working", TimingSetID: &timingSet.ID}
	}
	updates[6] = TimetableVersionWeekdayUpdate{ISOWeekday: 7, DayState: "non_working"}
	invalidTimingSetID := int64(999999999)
	invalidBatch := append([]TimetableVersionWeekdayUpdate(nil), updates...)
	invalidBatch[1].TimingSetID = &invalidTimingSetID
	if _, err := repo.SetTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, invalidBatch); err == nil {
		t.Fatal("expected invalid timing-set reference to reject the complete weekday batch")
	}

	afterRollback, err := repo.ListTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID)
	if err != nil { t.Fatalf("reload weekdays after rejected batch: %v", err) }
	if len(afterRollback) != 7 { t.Fatalf("weekday rows after rollback=%d, want 7", len(afterRollback)) }
	for _, day := range afterRollback {
		if day.DayState != "needs_review" || day.TimingSetID != nil {
			t.Fatalf("failed batch partially persisted weekday %d: state=%q timing_set=%v", day.ISOWeekday, day.DayState, day.TimingSetID)
		}
	}

	saved, err := repo.SetTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, updates)
	if err != nil { t.Fatalf("save complete seven-day calendar: %v", err) }
	if len(saved) != 7 { t.Fatalf("saved weekday rows=%d, want 7", len(saved)) }
	for _, day := range saved {
		if day.ISOWeekday == 7 {
			if day.DayState != "non_working" || day.TimingSetID != nil {
				t.Fatalf("Sunday state=%q timing_set=%v, want non_working with no timing set", day.DayState, day.TimingSetID)
			}
		} else if day.DayState != "working" || day.TimingSetID == nil || *day.TimingSetID != timingSet.ID {
			t.Fatalf("weekday %d state=%q timing_set=%v, want working and timing set %d", day.ISOWeekday, day.DayState, day.TimingSetID, timingSet.ID)
		}
	}
}


func TestTimetableVersionConfigurationFunctionsPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week", WeekdayMask: 127, Priority: 0, Name: "Saturday configuration", StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil { t.Fatalf("create timetable version: %v", err) }
	tx, err := fixture.pool.Begin(fixture.ctx); if err != nil { t.Fatalf("begin configuration transaction: %v", err) }; defer func(){ _ = tx.Rollback(fixture.ctx) }()
	if err := lockAcademicScheduleWrite(fixture.ctx, tx, fixture.schoolID); err != nil { t.Fatalf("lock schedule before configuration functions: %v", err) }
	var timingSetID int64
	if err := tx.QueryRow(fixture.ctx, "SELECT id FROM public.create_timetable_timing_set($1,$2,$3,$4,$5,$6)", fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, "Saturday clock", 1).Scan(&timingSetID); err != nil { t.Fatalf("create timing set through restricted function: %v", err) }
	var updatedName string
	var updatedOrder int
	if err := tx.QueryRow(fixture.ctx, `SELECT name,sort_order FROM public.update_timetable_timing_set($1,$2,$3,$4,$5,$6,$7)`,
		fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,timingSetID,"Saturday bell schedule",2).Scan(&updatedName,&updatedOrder); err != nil {
		t.Fatalf("rename and reorder draft timing set: %v",err)
	}
	if updatedName != "Saturday bell schedule" || updatedOrder != 2 {
		t.Fatalf("updated timing set name=%q order=%d, want renamed value and order 2",updatedName,updatedOrder)
	}
	if _,err := tx.Exec(fixture.ctx,"SAVEPOINT invalid_timing_set_update"); err != nil { t.Fatalf("savepoint invalid timing set update: %v",err) }
	if _,err := tx.Exec(fixture.ctx,`SELECT * FROM public.update_timetable_timing_set($1,$2,$3,$4,$5,$6,$7)`,
		fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,timingSetID,"   ",0); err == nil {
		t.Fatal("expected invalid timing-set name/order to be rejected")
	}
	if _,err := tx.Exec(fixture.ctx,"ROLLBACK TO SAVEPOINT invalid_timing_set_update"); err != nil { t.Fatalf("rollback invalid timing set update: %v",err) }

	var initialReady bool
	var initialUnresolved, initialMissingPeriods int
	var initialBlockers []string
	if err := tx.QueryRow(fixture.ctx, "SELECT is_ready,unresolved_weekday_count,missing_period_count,blockers FROM public.get_timetable_version_readiness($1,$2,$3)", fixture.schoolID,fixture.academicYearID,version.ID).Scan(&initialReady,&initialUnresolved,&initialMissingPeriods,&initialBlockers); err != nil {
		t.Fatalf("evaluate initial needs-review readiness: %v",err)
	}
	if initialReady || initialUnresolved!=7 || initialMissingPeriods!=0 || len(initialBlockers)!=1 {
		t.Fatalf("initial readiness ready=%v unresolved=%d missing_periods=%d blockers=%v; want all seven weekdays unresolved",initialReady,initialUnresolved,initialMissingPeriods,initialBlockers)
	}
	var weekdayState string; var linkedTimingSetID *int64
	if err := tx.QueryRow(fixture.ctx, "SELECT day_state,timing_set_id FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)", fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, 6, "working", timingSetID).Scan(&weekdayState,&linkedTimingSetID); err != nil { t.Fatalf("set selected Saturday as working: %v", err) }
	if weekdayState != "working" || linkedTimingSetID == nil || *linkedTimingSetID != timingSetID { t.Fatalf("working weekday state=%q timing_set_id=%v, want working and %d", weekdayState,linkedTimingSetID,timingSetID) }
	for day:=1;day<=7;day++ {
		if day==6 { continue }
		if _,err:=tx.Exec(fixture.ctx,"SELECT * FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)",fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,day,"non_working",nil);err!=nil {
			t.Fatalf("mark school-wide weekday %d non-working: %v",day,err)
		}
	}
	var ready bool
	var weekdayCount,unresolvedCount,scopeMismatchCount,workingCount,invalidTimingSetCount,missingPeriodCount int
	var blockers []string
	readinessSQL:="SELECT is_ready,weekday_count,unresolved_weekday_count,scope_mismatch_count,working_weekday_count,invalid_timing_set_count,missing_period_count,blockers FROM public.get_timetable_version_readiness($1,$2,$3)"
	if err:=tx.QueryRow(fixture.ctx,readinessSQL,fixture.schoolID,fixture.academicYearID,version.ID).Scan(&ready,&weekdayCount,&unresolvedCount,&scopeMismatchCount,&workingCount,&invalidTimingSetCount,&missingPeriodCount,&blockers);err!=nil{t.Fatalf("evaluate readiness before period exists: %v",err)}
	if ready||weekdayCount!=7||unresolvedCount!=0||scopeMismatchCount!=0||workingCount!=1||invalidTimingSetCount!=0||missingPeriodCount!=1||len(blockers)!=1{t.Fatalf("readiness before period: ready=%v weekdays=%d unresolved=%d scope_mismatch=%d working=%d invalid_sets=%d missing_periods=%d blockers=%v",ready,weekdayCount,unresolvedCount,scopeMismatchCount,workingCount,invalidTimingSetCount,missingPeriodCount,blockers)}
	if _,err:=tx.Exec(fixture.ctx,"INSERT INTO public.timetable_periods (school_id,academic_year_id,period_number,name,starts_at,ends_at,is_break,timing_set_id) VALUES($1,$2,1,'Saturday Period 1','08:00','08:45',FALSE,$3)",fixture.schoolID,fixture.academicYearID,timingSetID);err!=nil{t.Fatalf("insert version-owned non-break period for readiness: %v",err)}
	if err:=tx.QueryRow(fixture.ctx,readinessSQL,fixture.schoolID,fixture.academicYearID,version.ID).Scan(&ready,&weekdayCount,&unresolvedCount,&scopeMismatchCount,&workingCount,&invalidTimingSetCount,&missingPeriodCount,&blockers);err!=nil{t.Fatalf("evaluate complete calendar and period readiness: %v",err)}
	if !ready||weekdayCount!=7||unresolvedCount!=0||scopeMismatchCount!=0||workingCount!=1||invalidTimingSetCount!=0||missingPeriodCount!=0||len(blockers)!=0{t.Fatalf("readiness after period: ready=%v weekdays=%d unresolved=%d scope_mismatch=%d working=%d invalid_sets=%d missing_periods=%d blockers=%v",ready,weekdayCount,unresolvedCount,scopeMismatchCount,workingCount,invalidTimingSetCount,missingPeriodCount,blockers)}
	var listedSets,listedDays int
	if err := tx.QueryRow(fixture.ctx,"SELECT count(*) FROM public.list_timetable_timing_sets($1,$2,$3)",fixture.schoolID,fixture.academicYearID,version.ID).Scan(&listedSets); err != nil { t.Fatalf("list timing sets: %v",err) }
	if err := tx.QueryRow(fixture.ctx,"SELECT count(*) FROM public.list_timetable_version_weekdays($1,$2,$3)",fixture.schoolID,fixture.academicYearID,version.ID).Scan(&listedDays); err != nil { t.Fatalf("list weekdays: %v",err) }
	if listedSets != 1 || listedDays != 7 { t.Fatalf("listed timing sets=%d weekdays=%d, want 1 and 7",listedSets,listedDays) }
	if _,err := tx.Exec(fixture.ctx,"SAVEPOINT invalid_non_working_timing_set"); err != nil { t.Fatalf("savepoint invalid non-working timing set: %v",err) }
	if _,err := tx.Exec(fixture.ctx,"SELECT * FROM public.set_timetable_version_weekday($1,$2,$3,$4,$5,$6,$7)",fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,6,"non_working",timingSetID); err == nil { t.Fatal("expected non-working weekday with a timing set to be rejected") }
	if _,err := tx.Exec(fixture.ctx,"ROLLBACK TO SAVEPOINT invalid_non_working_timing_set"); err != nil { t.Fatalf("rollback invalid non-working timing set: %v",err) }
	if err := tx.Commit(fixture.ctx); err != nil { t.Fatalf("commit timetable configuration transaction: %v",err) }
}

 
func TestTimetableVersionTimingSetPeriodCataloguePostgresIntegration(t *testing.T) {
 fixture:=newStaffLeaveIntegrationFixture(t)
 repo:=NewAcademicRepository(fixture.pool)
 version,err:=repo.CreateTimetableVersion(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
  AcademicYearID:fixture.academicYearID,ScopeType:"school_default",DayScopeType:"all_week",WeekdayMask:127,Priority:0,Name:"Summer period catalogue",
 StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
 if err!=nil{t.Fatalf("create timetable version: %v",err)}
 firstSet,err:=repo.CreateTimetableTimingSet(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,"Summer",1)
 if err!=nil{t.Fatalf("create first timing set: %v",err)}
 secondSet,err:=repo.CreateTimetableTimingSet(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID,"Winter",2)
 if err!=nil{t.Fatalf("create second timing set: %v",err)}
 first,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,0,fixture.academicYearID,version.ID,firstSet.ID,1,"Period 1","08:00","08:45",false)
 if err!=nil{t.Fatalf("create first version-owned period: %v",err)}
 if first.TimingSetID==nil||*first.TimingSetID!=firstSet.ID{t.Fatalf("created period timing_set_id=%v, want %d",first.TimingSetID,firstSet.ID)}
 adjacent,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,0,fixture.academicYearID,version.ID,firstSet.ID,2,"Period 2","08:45","09:30",false)
 if err!=nil{t.Fatalf("adjacent half-open period should be accepted: %v",err)}
 if _,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,0,fixture.academicYearID,version.ID,firstSet.ID,3,"Overlap","09:00","09:45",false);err!=ErrInvalidTimetableInput{
  t.Fatalf("overlapping period error=%v, want ErrInvalidTimetableInput",err)
 }
 if _,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,0,fixture.academicYearID,version.ID,secondSet.ID,1,"Winter Period 1","08:00","08:45",false);err!=nil{
  t.Fatalf("same clock time in a separate timing set should be accepted: %v",err)
 }
 updated,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,first.ID,fixture.academicYearID,version.ID,firstSet.ID,1,"Morning Period","08:00","08:45",false)
 if err!=nil{t.Fatalf("update version-owned period: %v",err)}
 if updated.Name!="Morning Period"||updated.TimingSetID==nil||*updated.TimingSetID!=firstSet.ID{t.Fatalf("updated period=%+v",updated)}
 if _,err:=repo.SaveTimetableTimingSetPeriod(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,adjacent.ID,fixture.academicYearID,version.ID,secondSet.ID,2,"Cross-set edit","09:30","10:15",false);err!=ErrTimetableNotFound{
  t.Fatalf("cross-timing-set period edit error=%v, want ErrTimetableNotFound",err)
 }
 listed,err:=repo.ListTimetableVersionPeriods(fixture.ctx,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,version.ID)
 if err!=nil{t.Fatalf("list version periods: %v",err)}
 if len(listed)!=3{t.Fatalf("version period catalogue returned %d rows, want 3",len(listed))}
}

 
func TestTimetableVersionEntryRepositoryLifecyclePostgresIntegration(t *testing.T) {
 fixture:=newStaffLeaveIntegrationFixture(t)
 ctx:=fixture.ctx
 // The shared leave fixture intentionally uses a future planned AY. This
 // timetable-entry lifecycle probe exercises the real current-assignment
 // guard, so give it an isolated active AY spanning the school-local date.
 var academicYearID int64
 if err:=fixture.pool.QueryRow(ctx,`INSERT INTO public.academic_years(school_id,name,starts_on,ends_on,status)
  VALUES($1,'Version entry active test year',CURRENT_DATE - 30,CURRENT_DATE + 335,'active') RETURNING id`,fixture.schoolID).Scan(&academicYearID);err!=nil{
  t.Fatalf("create active timetable test Academic Year: %v",err)
 }
 tx,err:=fixture.pool.Begin(ctx);if err!=nil{t.Fatalf("begin version entry fixture: %v",err)}
 defer func(){ _ = tx.Rollback(ctx) }()
 suffix:=fmt.Sprint(time.Now().UnixNano())
 var classID,sectionID,subjectID,teacherID,assignmentID,teacherRoleID int64
 if err=tx.QueryRow(ctx,"INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id",fixture.schoolID,"Version Entry Class "+suffix).Scan(&classID);err!=nil{t.Fatalf("create class: %v",err)}
 if err=tx.QueryRow(ctx,"INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id",fixture.schoolID,academicYearID,classID).Scan(&sectionID);err!=nil{t.Fatalf("create section: %v",err)}
 if err=tx.QueryRow(ctx,"INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id",fixture.schoolID,"Version Entry Subject "+suffix).Scan(&subjectID);err!=nil{t.Fatalf("create subject: %v",err)}
 if err=tx.QueryRow(ctx,"INSERT INTO public.users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id",fixture.schoolID,"vet-"+suffix).Scan(&teacherID);err!=nil{t.Fatalf("create teacher user: %v",err)}
 if _,err=tx.Exec(ctx,"INSERT INTO public.staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status) VALUES($1,$2,$3,'Version Entry Teacher','Teacher','9876543290','teaching','active')",teacherID,fixture.schoolID,"VE-"+suffix);err!=nil{t.Fatalf("create teacher profile: %v",err)}
 if err=tx.QueryRow(ctx,"SELECT id FROM public.roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE",fixture.schoolID).Scan(&teacherRoleID);err!=nil{t.Fatalf("load teacher role: %v",err)}
 if _,err=tx.Exec(ctx,"INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)",teacherID,teacherRoleID,fixture.adminPrincipalID);err!=nil{t.Fatalf("assign teacher role: %v",err)}
 if err=tx.QueryRow(ctx,"INSERT INTO public.teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to) VALUES($1,$2,$3,$4,$5,$6,(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date,NULL) RETURNING id",fixture.schoolID,academicYearID,sectionID,subjectID,teacherID,fixture.adminPrincipalID).Scan(&assignmentID);err!=nil{t.Fatalf("create teacher subject assignment: %v",err)}
 if err=tx.Commit(ctx);err!=nil{t.Fatalf("commit entry fixture: %v",err)}
 repo:=NewAcademicRepository(fixture.pool)
 version,err:=repo.CreateTimetableVersion(ctx,fixture.adminPrincipalID,fixture.schoolID,CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),AcademicYearID:academicYearID,ScopeType:"school_default",DayScopeType:"all_week",WeekdayMask:127,Priority:0,Name:"Version entry lifecycle", StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
 if err!=nil{t.Fatalf("create version: %v",err)}
 set,err:=repo.CreateTimetableTimingSet(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID,"Regular",1)
 if err!=nil{t.Fatalf("create timing set: %v",err)}
 if _,err=repo.SetTimetableVersionWeekday(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID,1,"working",&set.ID);err!=nil{t.Fatalf("set Monday working: %v",err)}
 period,err:=repo.SaveTimetableTimingSetPeriod(ctx,fixture.adminPrincipalID,fixture.schoolID,0,academicYearID,version.ID,set.ID,1,"Period 1","08:00","08:45",false)
 if err!=nil{t.Fatalf("create version period: %v",err)}
 entry,err:=repo.SaveTimetableVersionEntry(ctx,fixture.adminPrincipalID,fixture.schoolID,0,academicYearID,version.ID,sectionID,assignmentID,period.ID,1,nil)
 if err!=nil{t.Fatalf("create version timetable entry: %v",err)}
 if entry.TimetableVersionID==nil||*entry.TimetableVersionID!=version.ID{t.Fatalf("created entry version id=%v, want %d",entry.TimetableVersionID,version.ID)}
 subTx,txErr:=fixture.pool.Begin(ctx);if txErr!=nil{t.Fatalf("begin direct substitution guard probe: %v",txErr)}
 if txErr=lockSchoolScheduleWrite(ctx,subTx,fixture.schoolID);txErr!=nil{_ = subTx.Rollback(ctx);t.Fatalf("hold school mutex for direct substitution guard probe: %v",txErr)}
 if _,txErr=subTx.Exec(ctx,`INSERT INTO public.staff_substitutions
  (school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,substitute_teacher_principal_id,reason,created_by_principal_id)
  VALUES($1,$2,$3,'2027-01-04',$4,$5,'Draft version substitution must be blocked',$6)`,
  fixture.schoolID,entry.ID,period.ID,teacherID,fixture.staffPrincipalID,fixture.adminPrincipalID);txErr==nil||!strings.Contains(txErr.Error(),"timetable entry is not operational for the requested cover date"){
  _ = subTx.Rollback(ctx);t.Fatalf("V127 direct substitution guard error=%v",txErr)
 }
 _ = subTx.Rollback(ctx)
 uncoveredTx,txErr:=fixture.pool.Begin(ctx);if txErr!=nil{t.Fatalf("begin direct uncovered guard probe: %v",txErr)}
 if txErr=lockSchoolScheduleWrite(ctx,uncoveredTx,fixture.schoolID);txErr!=nil{_ = uncoveredTx.Rollback(ctx);t.Fatalf("hold school mutex for direct uncovered guard probe: %v",txErr)}
 if _,txErr=uncoveredTx.Exec(ctx,`INSERT INTO public.staff_substitution_uncovered_periods
  (school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
  VALUES($1,$2,'2027-01-04','Draft version uncovered decision must be blocked',$3)`,
  fixture.schoolID,entry.ID,fixture.adminPrincipalID);txErr==nil||!strings.Contains(txErr.Error(),"timetable entry is not operational for the requested cover date"){
  _ = uncoveredTx.Rollback(ctx);t.Fatalf("V127 direct uncovered guard error=%v",txErr)
 }
 _ = uncoveredTx.Rollback(ctx)
 listed,err:=repo.ListTimetableVersionEntries(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID)
 if err!=nil||len(listed)!=1||listed[0].ID!=entry.ID{t.Fatalf("list version entries=%+v err=%v",listed,err)}
 room:="Room 12"
 updated,err:=repo.SaveTimetableVersionEntry(ctx,fixture.adminPrincipalID,fixture.schoolID,entry.ID,academicYearID,version.ID,sectionID,assignmentID,period.ID,1,&room)
 if err!=nil{t.Fatalf("update version timetable entry: %v",err)}
 if updated.Room==nil||*updated.Room!=room{t.Fatalf("updated room=%v want %q",updated.Room,room)}
 if err=repo.DeleteTimetableVersionEntry(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID,entry.ID);err!=nil{t.Fatalf("delete version timetable entry: %v",err)}
 listed,err=repo.ListTimetableVersionEntries(ctx,fixture.adminPrincipalID,fixture.schoolID,academicYearID,version.ID)
 if err!=nil||len(listed)!=0{t.Fatalf("version entries after delete=%+v err=%v",listed,err)}
}


func TestTimetableVersionDraftMetadataUpdateV145PostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Original draft timetable",
	StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil {
		t.Fatalf("create draft timetable: %v", err)
	}

	updated, err := repo.UpdateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Updated draft timetable",
	StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"), AutoPublish: false,
	})
	if err != nil {
		t.Fatalf("update draft timetable through V145 function: %v", err)
	}
	if updated.ID != version.ID || updated.Status != "draft" || updated.Name != "Updated draft timetable" ||
		updated.ScopeType != "school_default" || updated.SectionID != nil ||
		updated.DayScopeType != "all_week" || updated.WeekdayMask != 127 || updated.Priority != 0 ||
		updated.UpdatedByPrincipalID == nil || *updated.UpdatedByPrincipalID != fixture.adminPrincipalID {
		t.Fatalf("updated timetable metadata mismatch: %+v", updated)
	}

	var auditCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.audit_events
		 WHERE school_id=$1 AND actor_principal_id=$2
		   AND action='school.timetable.version.updated'
		   AND resource_type='timetable_version' AND resource_id=$3 AND outcome='success'`,
		fixture.schoolID, fixture.adminPrincipalID, fmt.Sprint(version.ID)).Scan(&auditCount); err != nil {
		t.Fatalf("count draft version update audit: %v", err)
	}
	if auditCount != 1 {
		t.Fatalf("draft version update audit count=%d, want 1", auditCount)
	}
}


func TestTimetableVersionAutoPublishRejectsInclusiveDateOverlapPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	firstStart, firstEnd := fixture.fixtureDate(3, 1), fixture.fixtureDate(3, 31)
	firstID := createAutoPublishVersionForScheduleIntegration(t, fixture, "Auto-publish March", firstStart, firstEnd)
	var scheduledCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.timetable_publication_schedules
		WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled' AND effective_from=$3::date
	`, fixture.schoolID, firstID, firstStart).Scan(&scheduledCount); err != nil {
		t.Fatalf("verify Auto-publish schedule was created: %v", err)
	}
	if scheduledCount != 1 { t.Fatalf("pending schedule count=%d, want 1", scheduledCount) }

	cases := []struct{name, start, end, overlapStart string}{
		{name:"same-day inclusive boundary", start:firstEnd, end:fixture.fixtureDate(4,15), overlapStart:firstEnd},
		{name:"contained range", start:fixture.fixtureDate(3,10), end:fixture.fixtureDate(3,20), overlapStart:fixture.fixtureDate(3,10)},
		{name:"covering range", start:fixture.fixtureDate(2,15), end:fixture.fixtureDate(4,15), overlapStart:firstStart},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
				AcademicYearID: fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
					WeekdayMask:127, Priority:0, Name:"Conflicting "+tc.name,
					StartDate:timetableVersionTestDate(tc.start), EndDate:timetableVersionTestDate(tc.end), AutoPublish:true,
				})
			if !errors.Is(err, ErrTimetableAutoPublishOverlap) {
				t.Fatalf("overlap create error=%v, want ErrTimetableAutoPublishOverlap", err)
			}
			if !strings.Contains(err.Error(), "Auto-publish March") || !strings.Contains(err.Error(), tc.overlapStart) {
				t.Fatalf("overlap error lacks conflicting timetable name/exact overlap date: %v", err)
			}
		})
	}

	// Auto-publish OFF permits overlapping configured date windows. Turning it
	// ON through Edit must run the same authoritative overlap guard.
	offVersion, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
		WeekdayMask:127, Priority:0, Name:"Manual-only overlapping window",
		StartDate:timetableVersionTestDate(fixture.fixtureDate(3,15)), EndDate:timetableVersionTestDate(fixture.fixtureDate(4,15)), AutoPublish:false,
	})
	if err != nil { t.Fatalf("create manual-only overlapping window: %v", err) }
	_, err = repo.UpdateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, offVersion.ID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
		WeekdayMask:127, Priority:0, Name:"Manual-only overlapping window",
		StartDate:timetableVersionTestDate(fixture.fixtureDate(3,15)), EndDate:timetableVersionTestDate(fixture.fixtureDate(4,15)), AutoPublish:true,
	})
	if !errors.Is(err, ErrTimetableAutoPublishOverlap) {
		t.Fatalf("enabling Auto-publish on overlapping date window error=%v, want ErrTimetableAutoPublishOverlap", err)
	}

	// Adjacent, non-overlapping windows remain valid because End Date is inclusive.
	createAutoPublishVersionForScheduleIntegration(t, fixture, "Auto-publish April", fixture.fixtureDate(4,1), fixture.fixtureDate(4,30))

	// Explicit OFF cancels only this version's pending schedule.
	if _, err := repo.UpdateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, firstID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
		WeekdayMask:127, Priority:0, Name:"Auto-publish March",
		StartDate:timetableVersionTestDate(firstStart), EndDate:timetableVersionTestDate(firstEnd), AutoPublish:false,
	}); err != nil { t.Fatalf("turn Auto-publish OFF: %v", err) }
	var cancelledCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.timetable_publication_schedules
		WHERE school_id=$1 AND timetable_version_id=$2 AND status='cancelled'
	`, fixture.schoolID, firstID).Scan(&cancelledCount); err != nil {
		t.Fatalf("verify pending schedule cancellation: %v", err)
	}
	if cancelledCount != 1 { t.Fatalf("cancelled schedule count=%d, want 1", cancelledCount) }
}


func TestTimetableVersionAutoPublishRequiresPublicationReadinessPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	startDate, endDate := fixture.fixtureDate(3,1), fixture.fixtureDate(3,31)
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
		WeekdayMask:127, Priority:0, Name:"Not-ready Auto-publish candidate",
		StartDate:timetableVersionTestDate(startDate), EndDate:timetableVersionTestDate(endDate), AutoPublish:false,
	})
	if err != nil { t.Fatalf("create manual-only draft: %v", err) }
	_, err = repo.UpdateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID:fixture.academicYearID, ScopeType:"school_default", DayScopeType:"all_week",
		WeekdayMask:127, Priority:0, Name:"Not-ready Auto-publish candidate",
		StartDate:timetableVersionTestDate(startDate), EndDate:timetableVersionTestDate(endDate), AutoPublish:true,
	})
	if !errors.Is(err, ErrTimetablePublicationBlocked) {
		t.Fatalf("enable Auto-publish for unready timetable error=%v, want ErrTimetablePublicationBlocked", err)
	}
	var autoPublish bool
	var schedules int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT v.auto_publish,
		       (SELECT count(*) FROM public.timetable_publication_schedules s
		         WHERE s.school_id=v.school_id AND s.timetable_version_id=v.id
		           AND s.status IN ('scheduled','processing'))
		FROM public.timetable_versions v WHERE v.id=$1 AND v.school_id=$2
	`, version.ID, fixture.schoolID).Scan(&autoPublish, &schedules); err != nil {
		t.Fatalf("verify rejected Auto-publish update rolled back: %v", err)
	}
	if autoPublish || schedules != 0 {
		t.Fatalf("rejected Auto-publish persisted flag=%v pending schedules=%d; want false and zero", autoPublish, schedules)
	}
}


func TestDeleteTimetableVersionTombstonesOnlySelectedVersionPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	startDate := timetableVersionTestDate(fixture.fixtureDate(3, 1))
	endDate := timetableVersionTestDate(fixture.fixtureDate(3, 31))
	create := func(name string) *TimetableVersion {
		item, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: fixture.academicYearID, ScopeType: "school_default",
			DayScopeType: "all_week", WeekdayMask: 127, Priority: 0, Name: name,
			StartDate: startDate, EndDate: endDate, AutoPublish: false,
		})
		if err != nil { t.Fatalf("create %s: %v", name, err) }
		return item
	}
	configure := func(versionID int64, name string) {
		timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
			fixture.academicYearID, versionID, name, 1)
		if err != nil { t.Fatalf("create %s timing set: %v", name, err) }
		updates := make([]TimetableVersionWeekdayUpdate, 0, 7)
		for day := 1; day <= 7; day++ {
			if day == 1 {
				setID := timingSet.ID
				updates = append(updates, TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "working", TimingSetID: &setID})
			} else {
				updates = append(updates, TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "non_working"})
			}
		}
		if _, err := repo.SetTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
			fixture.academicYearID, versionID, updates); err != nil {
			t.Fatalf("configure %s weekdays: %v", name, err)
		}
	}
	target := create("Version selected for deletion")
	keep := create("Independent timetable to retain")
	configure(target.ID, "Target timing")
	configure(keep.ID, "Keep timing")
	if _,err:=fixture.pool.Exec(fixture.ctx,`UPDATE public.timetable_versions SET source_version_id=$1 WHERE id=$2 AND school_id=$3`,target.ID,keep.ID,fixture.schoolID);err!=nil{t.Fatalf("link newer draft to source: %v",err)}

	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, target.ID); err != nil {
		t.Fatalf("delete selected timetable version: %v", err)
	}
	var deletedAuditCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.audit_events
		WHERE school_id=$1 AND actor_principal_id=$2
		  AND action='school.timetable.version.deleted'
		  AND resource_type='timetable_version' AND resource_id=$3
	`, fixture.schoolID, fixture.adminPrincipalID, fmt.Sprint(target.ID)).Scan(&deletedAuditCount); err != nil {
		t.Fatalf("verify draft timetable deletion audit event: %v", err)
	}
	if deletedAuditCount != 1 {
		t.Fatalf("draft timetable deletion audit events=%d; want 1", deletedAuditCount)
	}

	var targetCount, targetTimingSets, targetWeekdays, keepCount, keepTimingSets, keepWeekdays int
	err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  (SELECT count(*) FROM public.timetable_versions WHERE school_id=$1 AND id=$2),
		  (SELECT count(*) FROM public.timetable_timing_sets WHERE school_id=$1 AND timetable_version_id=$2),
		  (SELECT count(*) FROM public.timetable_version_weekdays WHERE school_id=$1 AND timetable_version_id=$2),
		  (SELECT count(*) FROM public.timetable_versions WHERE school_id=$1 AND id=$3),
		  (SELECT count(*) FROM public.timetable_timing_sets WHERE school_id=$1 AND timetable_version_id=$3),
		  (SELECT count(*) FROM public.timetable_version_weekdays WHERE school_id=$1 AND timetable_version_id=$3)
	`, fixture.schoolID, target.ID, keep.ID).Scan(&targetCount, &targetTimingSets, &targetWeekdays, &keepCount, &keepTimingSets, &keepWeekdays)
	if err != nil { t.Fatalf("verify individual timetable deletion: %v", err) }
	if targetCount != 1 || targetTimingSets != 1 || targetWeekdays != 7 {
		t.Fatalf("selected timetable history was not retained: version=%d timing_sets=%d weekdays=%d", targetCount, targetTimingSets, targetWeekdays)
	}
	var removalAction string
	if err := fixture.pool.QueryRow(fixture.ctx, `SELECT removal_action FROM public.timetable_version_archives WHERE school_id=$1 AND timetable_version_id=$2`, fixture.schoolID, target.ID).Scan(&removalAction); err != nil {
		t.Fatalf("read selected timetable tombstone: %v", err)
	}
	if removalAction != "deleted" { t.Fatalf("removal_action=%q, want deleted", removalAction) }
	if keepCount != 1 || keepTimingSets != 1 || keepWeekdays != 7 {
		t.Fatalf("unrelated timetable was changed: version=%d timing_sets=%d weekdays=%d", keepCount, keepTimingSets, keepWeekdays)
	}
	var detachedSource *int64
	if err:=fixture.pool.QueryRow(fixture.ctx,`SELECT source_version_id FROM public.timetable_versions WHERE id=$1 AND school_id=$2`,keep.ID,fixture.schoolID).Scan(&detachedSource);err!=nil{t.Fatalf("read source link: %v",err)}
	if detachedSource==nil || *detachedSource!=target.ID { t.Fatalf("source_version_id=%v, want preserved reference to tombstoned timetable %d",detachedSource,target.ID) }
	var disabledTriggers int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM pg_catalog.pg_trigger
		 WHERE NOT tgisinternal AND tgenabled <> 'O'
		   AND tgrelid IN ('public.timetable_versions'::regclass,
		     'public.timetable_timing_sets'::regclass,'public.timetable_version_weekdays'::regclass,
		     'public.timetable_periods'::regclass,'public.timetable_entries'::regclass,
		     'public.staff_substitutions'::regclass,'public.staff_substitution_uncovered_periods'::regclass,
		     'public.timetable_publications'::regclass,'public.timetable_publication_school_lineage'::regclass)
	`).Scan(&disabledTriggers); err != nil { t.Fatalf("verify deletion trigger restoration: %v", err) }
	if disabledTriggers != 0 { t.Fatalf("deletion left %d user triggers disabled", disabledTriggers) }
}


func TestDeletePublishedTimetableVersionWithdrawsAndTombstonesAtomicallyV178PostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	// Give this fixture an active year spanning both a prior and upcoming
	// school-local Monday so withdrawal can prove past/future history behavior.
	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.academic_years
		   SET starts_on=(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date-60,
		       ends_on=(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date+365,
		       status='active'
		 WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID); err != nil {
		t.Fatalf("prepare active academic-year window for substitution history: %v", err)
	}
	var yearStart, yearEnd, pastMonday, futureMonday, uncoveredMonday string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD'),
		       to_char(date_trunc('week',(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date)::date-7,'YYYY-MM-DD'),
		       to_char(date_trunc('week',(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date)::date+7,'YYYY-MM-DD'),
		       to_char(date_trunc('week',(CURRENT_TIMESTAMP AT TIME ZONE 'Asia/Kolkata')::date)::date-14,'YYYY-MM-DD')
		  FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID).Scan(&yearStart,&yearEnd,&pastMonday,&futureMonday,&uncoveredMonday); err != nil {
		t.Fatalf("load academic-year dates for publication fixture: %v", err)
	}
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "Published delete requires signed lifecycle",
		StartDate: &yearStart, EndDate: &yearEnd,
	})
	if err != nil { t.Fatalf("create published-delete guard version: %v", err) }

	timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, "Published guard timing", 1)
	if err != nil { t.Fatalf("create published guard timing set: %v", err) }
	updates := make([]TimetableVersionWeekdayUpdate, 0, 7)
	for day := 1; day <= 7; day++ {
		if day == 1 {
			setID := timingSet.ID
			updates = append(updates, TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "working", TimingSetID: &setID})
		} else {
			updates = append(updates, TimetableVersionWeekdayUpdate{ISOWeekday: day, DayState: "non_working"})
		}
	}
	if _, err := repo.SetTimetableVersionWeekdays(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID, version.ID, updates); err != nil {
		t.Fatalf("configure published guard weekdays: %v", err)
	}
	period, err := repo.SaveTimetableTimingSetPeriod(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, 0,
		fixture.academicYearID, version.ID, timingSet.ID, 1, "Guard period", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create published guard period: %v", err) }

	// Build one real recurring lesson with an eligible substitute so V177's
	// withdrawal trigger has valid dated cover rows and an uncovered decision.
	txFixture, err := fixture.pool.Begin(fixture.ctx)
	if err != nil { t.Fatalf("begin substitution history fixture: %v", err) }
	var classID, sectionID, subjectID, substituteID, originalAssignmentID int64
	suffix := fmt.Sprint(time.Now().UnixNano())
	if err := txFixture.QueryRow(fixture.ctx, `INSERT INTO public.classes(school_id,name) VALUES($1,$2) RETURNING id`, fixture.schoolID, "Published Delete Class "+suffix).Scan(&classID); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create history class: %v", err) }
	if err := txFixture.QueryRow(fixture.ctx, `INSERT INTO public.sections(school_id,academic_year_id,class_id,name) VALUES($1,$2,$3,'A') RETURNING id`, fixture.schoolID, fixture.academicYearID, classID).Scan(&sectionID); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create history section: %v", err) }
	if err := txFixture.QueryRow(fixture.ctx, `INSERT INTO public.subjects(school_id,name) VALUES($1,$2) RETURNING id`, fixture.schoolID, "Published Delete Subject "+suffix).Scan(&subjectID); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create history subject: %v", err) }
	if err := txFixture.QueryRow(fixture.ctx, `INSERT INTO public.users(school_id,username,password_hash,status) VALUES($1,$2,'integration-password-hash','active') RETURNING principal_id`, fixture.schoolID, "pd-sub-"+suffix).Scan(&substituteID); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create substitute login: %v", err) }
	if _, err := txFixture.Exec(fixture.ctx, `INSERT INTO public.staff_profiles(principal_id,school_id,employee_code,full_name,designation,mobile_number,staff_type,employment_status) VALUES($1,$2,$3,'Published Delete Substitute','Teacher','9876543288','teaching','active')`, substituteID, fixture.schoolID, "PD-"+suffix); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create substitute profile: %v", err) }
	if _,err:=txFixture.Exec(fixture.ctx,`UPDATE public.staff_profiles SET staff_type='teaching',designation='Teacher' WHERE principal_id=$1 AND school_id=$2`,fixture.staffPrincipalID,fixture.schoolID);err!=nil{_ = txFixture.Rollback(fixture.ctx);t.Fatalf("promote original teacher fixture profile: %v",err)}
	var teacherRoleID int64
	if err:=txFixture.QueryRow(fixture.ctx,`SELECT id FROM public.roles WHERE school_id=$1 AND principal_type='staff' AND scope_type='school' AND role_key='teacher' AND is_system=TRUE`,fixture.schoolID).Scan(&teacherRoleID);err!=nil{_ = txFixture.Rollback(fixture.ctx);t.Fatalf("load teacher role for deletion fixture: %v",err)}
	for _, teacherID := range []int64{fixture.staffPrincipalID, substituteID} {
		if _,err:=txFixture.Exec(fixture.ctx,`INSERT INTO public.principal_roles(principal_id,role_id,assigned_by) VALUES($1,$2,$3)`,teacherID,teacherRoleID,fixture.adminPrincipalID);err!=nil{_ = txFixture.Rollback(fixture.ctx);t.Fatalf("assign Teacher role to deletion fixture principal: %v",err)}
		var id int64
		if err := txFixture.QueryRow(fixture.ctx, `INSERT INTO public.teacher_subject_assignments(school_id,academic_year_id,section_id,subject_id,teacher_principal_id,assigned_by_principal_id,effective_from,effective_to) VALUES($1,$2,$3,$4,$5,$6,$7::date,NULL) RETURNING id`, fixture.schoolID, fixture.academicYearID, sectionID, subjectID, teacherID, fixture.adminPrincipalID, yearStart).Scan(&id); err != nil { _ = txFixture.Rollback(fixture.ctx); t.Fatalf("create teacher subject assignment: %v", err) }
		if teacherID == fixture.staffPrincipalID { originalAssignmentID = id }
	}
	if err := txFixture.Commit(fixture.ctx); err != nil { t.Fatalf("commit substitution history fixture: %v", err) }
	entry, err := repo.SaveTimetableVersionEntry(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, 0, fixture.academicYearID, version.ID, sectionID, originalAssignmentID, period.ID, 1, nil)
	if err != nil { t.Fatalf("create published-delete history lesson: %v", err) }
	tx, err := fixture.pool.Begin(fixture.ctx)
	if err != nil { t.Fatalf("begin published-delete guard fixture: %v", err) }
	defer func(){ _ = tx.Rollback(fixture.ctx) }()
	if err := lockAcademicScheduleWrite(fixture.ctx, tx, fixture.schoolID); err != nil {
		t.Fatalf("lock school schedule for published-delete guard fixture: %v", err)
	}
	var publicationID int64
	if err := tx.QueryRow(fixture.ctx, `
		INSERT INTO public.timetable_publications(
			school_id,academic_year_id,scope_type,section_id,day_scope_type,weekday_mask,
			priority,timetable_version_id,effective_from,supersedes_publication_id,
			published_by_principal_id,reason
		) VALUES($1,$2,'school_default',NULL,'all_week',127,0,$3,$5::date,NULL,$4,
		         'Guard test without signed lifecycle event')
		RETURNING id
	`, fixture.schoolID, fixture.academicYearID, version.ID, fixture.adminPrincipalID, yearStart).Scan(&publicationID); err != nil {
		t.Fatalf("insert publication ledger row: %v", err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_school_lineage(publication_id,school_id,predecessor_publication_id,effective_from)
		VALUES($1,$2,NULL,$3::date)
	`, publicationID, fixture.schoolID, yearStart); err != nil {
		t.Fatalf("insert publication lineage row: %v", err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		INSERT INTO public.timetable_publication_lifecycle_events(
			school_id,event_type,publication_id,predecessor_event_id,effective_school_date,
			actor_principal_id,reason,recorded_at,provenance
		) VALUES($1,'published',$2,NULL,$3::date,$4,'Published-delete integration fixture',
		         statement_timestamp(),'migration_backfill')
	`, fixture.schoolID, publicationID, yearStart, fixture.adminPrincipalID); err != nil {
		t.Fatalf("insert migration-provenance lifecycle publish event: %v", err)
	}
	if _, err := tx.Exec(fixture.ctx, `
		UPDATE public.timetable_versions SET status='published',updated_by_principal_id=$1,updated_at=statement_timestamp()
		 WHERE id=$2 AND school_id=$3 AND status='draft'
	`, fixture.adminPrincipalID, version.ID, fixture.schoolID); err != nil {
		t.Fatalf("mark guard fixture Published: %v", err)
	}
	if err := tx.Commit(fixture.ctx); err != nil { t.Fatalf("commit published-delete guard fixture: %v", err) }

	// Only create operational substitution/uncovered history after the fixture
	// publication is active; their database guards reject Draft timetable entries.
	for _, coverDate := range []string{pastMonday, futureMonday} {
		if _, err := fixture.pool.Exec(fixture.ctx, `
			INSERT INTO public.staff_substitutions(
				school_id,timetable_entry_id,period_id,cover_date,original_teacher_principal_id,
				substitute_teacher_principal_id,reason,created_by_principal_id
			) VALUES($1,$2,$3,$4::date,$5,$6,'Published timetable deletion history test',$7)
		`, fixture.schoolID, entry.ID, period.ID, coverDate, fixture.staffPrincipalID, substituteID, fixture.adminPrincipalID); err != nil {
			t.Fatalf("insert dated substitution for %s: %v", coverDate, err)
		}
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		INSERT INTO public.staff_substitution_uncovered_periods(school_id,timetable_entry_id,cover_date,reason,recorded_by_principal_id)
		VALUES($1,$2,$3::date,'Preserve uncovered decision after timetable deletion',$4)
	`, fixture.schoolID, entry.ID, uncoveredMonday, fixture.adminPrincipalID); err != nil {
		t.Fatalf("insert uncovered-period history: %v", err)
	}

	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID); err != nil {
		t.Fatalf("delete Published timetable through signed withdrawal + tombstone transaction: %v", err)
	}
	// Historical dates before the signed withdrawal still resolve from the
	// retained publication snapshot. The first date after withdrawal must be
	// an intentional gap, never a fallback to an older publication.
	beforeWithdrawal, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID, pastMonday,
	)
	if err != nil {
		t.Fatalf("resolve retained pre-withdrawal timetable date: %v", err)
	}
	if beforeWithdrawal == nil || beforeWithdrawal.TimetableVersionID != version.ID {
		t.Fatalf("pre-withdrawal date resolved %+v; want retained timetable version %d", beforeWithdrawal, version.ID)
	}
	afterWithdrawal, err := repo.ResolvePublishedTimetableForDate(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, sectionID, futureMonday,
	)
	if err != nil {
		t.Fatalf("resolve post-withdrawal timetable date: %v", err)
	}
	if afterWithdrawal != nil {
		t.Fatalf("post-withdrawal date resolved %+v; want no timetable and no fallback", afterWithdrawal)
	}
	var status string
	var tombstones, publicationRows, lifecycleEvents, deleteAudits int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT v.status,
		       (SELECT count(*) FROM public.timetable_version_archives a
		         WHERE a.school_id=v.school_id AND a.timetable_version_id=v.id AND a.removal_action='deleted'),
		       (SELECT count(*) FROM public.timetable_publications p
		         WHERE p.school_id=v.school_id AND p.timetable_version_id=v.id),
		       (SELECT count(*) FROM public.timetable_publication_lifecycle_events e
		         JOIN public.timetable_publications p ON p.id=e.publication_id AND p.school_id=e.school_id
		         WHERE p.school_id=v.school_id AND p.timetable_version_id=v.id),
		       (SELECT count(*) FROM public.audit_events a
		         WHERE a.school_id=v.school_id AND a.action='school.timetable.version.deleted'
		           AND a.resource_type='timetable_version' AND a.resource_id=v.id::text)
		FROM public.timetable_versions v WHERE v.school_id=$1 AND v.id=$2
	`, fixture.schoolID, version.ID).Scan(&status, &tombstones, &publicationRows, &lifecycleEvents, &deleteAudits); err != nil {
		t.Fatalf("verify Published deletion retained history: %v", err)
	}
	if status!="draft" || tombstones!=1 || publicationRows!=1 || lifecycleEvents!=2 || deleteAudits!=1 {
		t.Fatalf("Published deletion state status=%q tombstones=%d publications=%d lifecycle_events=%d delete_audits=%d; want draft,1,1,2,1",
			status,tombstones,publicationRows,lifecycleEvents,deleteAudits)
	}
	var pastStatus, futureStatus string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  (SELECT status FROM public.staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date),
		  (SELECT status FROM public.staff_substitutions WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$4::date)
	`, fixture.schoolID, entry.ID, pastMonday, futureMonday).Scan(&pastStatus,&futureStatus); err != nil {
		t.Fatalf("read substitution states after Published deletion: %v", err)
	}
	if pastStatus!="active" || futureStatus!="cancelled" {
		t.Fatalf("substitution states after withdrawal past=%q future=%q; want active/cancelled", pastStatus, futureStatus)
	}
	var uncoveredCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.staff_substitution_uncovered_periods
		 WHERE school_id=$1 AND timetable_entry_id=$2 AND cover_date=$3::date AND status='open'
	`, fixture.schoolID, entry.ID, uncoveredMonday).Scan(&uncoveredCount); err != nil {
		t.Fatalf("verify uncovered-period history retained: %v", err)
	}
	if uncoveredCount!=1 { t.Fatalf("uncovered-period history count=%d; want 1 preserved open record", uncoveredCount) }
	var substitutionAuditCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.audit_events
		 WHERE school_id=$1 AND action='staff.substitution.cancelled'
		   AND resource_type='staff_substitution'
		   AND metadata->>'timetable_version_id'=$2
		   AND metadata->>'cover_date'=$3
	`, fixture.schoolID, fmt.Sprint(version.ID), futureMonday).Scan(&substitutionAuditCount); err != nil {
		t.Fatalf("verify future-cover cancellation audit: %v", err)
	}
	if substitutionAuditCount!=1 { t.Fatalf("future substitution cancellation audit count=%d; want 1", substitutionAuditCount) }
}

func TestTimetableVersionDeleteCreatesHistoryPreservingTombstoneV178PostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepositoryWithPublicationSecurity(
		fixture.pool, fixture.pool, "v178-integration-test", []byte(strings.Repeat("k", 32)),
	)
	version, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
		AcademicYearID: fixture.academicYearID, ScopeType: "school_default", DayScopeType: "all_week",
		WeekdayMask: 127, Priority: 0, Name: "History-preserving deletion",
		StartDate: timetableVersionTestDate("2026-01-01"), EndDate: timetableVersionTestDate("2026-12-31"),
	})
	if err != nil { t.Fatalf("create tombstone test timetable: %v", err) }
	timingSet, err := repo.CreateTimetableTimingSet(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		fixture.academicYearID, version.ID, "Regular", 1)
	if err != nil { t.Fatalf("create tombstone test timing set: %v", err) }
	period, err := repo.SaveTimetableTimingSetPeriod(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID,
		0, fixture.academicYearID, version.ID, timingSet.ID, 1, "Period 1", "09:00", "09:40", false)
	if err != nil { t.Fatalf("create tombstone test period: %v", err) }

	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID); err != nil {
		t.Fatalf("delete timetable through V178 tombstone path: %v", err)
	}

	var versionCount, timingSetCount, periodCount, tombstoneCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_versions WHERE school_id=$1 AND id=$2),
			(SELECT count(*) FROM public.timetable_timing_sets WHERE school_id=$1 AND timetable_version_id=$2),
			(SELECT count(*) FROM public.timetable_periods WHERE school_id=$1 AND id=$3),
			(SELECT count(*) FROM public.timetable_version_archives
			  WHERE school_id=$1 AND timetable_version_id=$2 AND removal_action='deleted')
	`, fixture.schoolID, version.ID, period.ID).Scan(&versionCount, &timingSetCount, &periodCount, &tombstoneCount); err != nil {
		t.Fatalf("verify retained timetable rows and tombstone: %v", err)
	}
	if versionCount != 1 || timingSetCount != 1 || periodCount != 1 || tombstoneCount != 1 {
		t.Fatalf("tombstone preservation counts version=%d timing_sets=%d periods=%d tombstones=%d; want 1 each",
			versionCount, timingSetCount, periodCount, tombstoneCount)
	}
	listed, err := repo.ListTimetableVersions(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID)
	if err != nil { t.Fatalf("list versions after tombstone: %v", err) }
	for _, item := range listed {
		if item.ID == version.ID { t.Fatal("tombstoned timetable remained in the normal Versions list") }
	}

	if _, err := fixture.pool.Exec(fixture.ctx,
		`UPDATE public.timetable_periods SET name='Changed after deletion' WHERE id=$1`, period.ID); err == nil ||
		!strings.Contains(strings.ToLower(err.Error()), "deleted timetable") {
		t.Fatalf("tombstoned period mutation error=%v, want tombstone guard rejection", err)
	}

	// A repeated request is idempotent and does not create a second deletion audit.
	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID); err != nil {
		t.Fatalf("repeat tombstone delete: %v", err)
	}
	var deletionAuditCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT count(*) FROM public.audit_events
		 WHERE school_id=$1 AND action='school.timetable.version.deleted'
		   AND resource_type='timetable_version' AND resource_id=$2
	`, fixture.schoolID, fmt.Sprint(version.ID)).Scan(&deletionAuditCount); err != nil {
		t.Fatalf("count deletion audit events: %v", err)
	}
	if deletionAuditCount != 1 { t.Fatalf("deletion audit count=%d, want 1", deletionAuditCount) }
}

// A worker may already hold a processing lease when a user deletes its Draft.
// The school schedule mutex and tombstone transaction must fence that lease so
// the stale worker cannot publish after deletion commits.
func TestV178DeleteFencesClaimedAutoPublishWorker(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	var today, yearEnd string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT (statement_timestamp() AT TIME ZONE timezone)::date::text,
		       ((statement_timestamp() AT TIME ZONE timezone)::date + INTERVAL '1 year' - INTERVAL '1 day')::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&today, &yearEnd); err != nil {
		t.Fatalf("load school-local worker window: %v", err)
	}
	if _, err := fixture.pool.Exec(fixture.ctx, `
		UPDATE public.academic_years SET starts_on=$2::date, ends_on=$3::date
		WHERE id=$1 AND school_id=$4
	`, fixture.academicYearID, today, yearEnd, fixture.schoolID); err != nil {
		t.Fatalf("align disposable academic year with worker date: %v", err)
	}
	versionID := createAutoPublishVersionForScheduleIntegration(t, fixture,
		"V178 delete worker fence", today, yearEnd)
	repo := NewAcademicRepositoryWithPublicationSecurity(
		fixture.pool, fixture.pool, "v178-worker-fence-test", []byte(strings.Repeat("w", 32)),
	)
	var scheduleID int64
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT id FROM public.timetable_publication_schedules
		WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
		ORDER BY id DESC LIMIT 1
	`, fixture.schoolID, versionID).Scan(&scheduleID); err != nil {
		t.Fatalf("load Auto-publish schedule: %v", err)
	}
	claimed, err := scanTimetablePublicationSchedule(fixture.pool.QueryRow(fixture.ctx, `
		SELECT `+timetablePublicationScheduleColumns+`
		FROM public.claim_due_timetable_publication_schedules(1)
		WHERE id=$1
	`, scheduleID))
	if err != nil {
		t.Fatalf("claim Auto-publish worker lease before deletion: %v", err)
	}
	if claimed.LeaseToken == "" || claimed.Status != "processing" {
		t.Fatalf("worker claim is not active: %+v", claimed)
	}

	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, versionID); err != nil {
		t.Fatalf("delete Draft while worker lease is claimed: %v", err)
	}
	// Exercise the real worker processing entrypoint after deletion wins the
	// mutex. The stale claim must be treated as terminal cancellation, not
	// retried, failed, or published.
	if err := repo.processClaimedTimetablePublicationSchedule(fixture.ctx, *claimed); err != nil {
		t.Fatalf("process stale claimed schedule after deletion: %v", err)
	}
	var status string
	var leaseAfter *string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT status,lease_token::text FROM public.timetable_publication_schedules
		WHERE id=$1 AND school_id=$2
	`, scheduleID, fixture.schoolID).Scan(&status, &leaseAfter); err != nil {
		t.Fatalf("read worker lease after tombstone: %v", err)
	}
	if status != "cancelled" || leaseAfter != nil {
		t.Fatalf("claimed worker lease after deletion status=%q token=%v; want cancelled and NULL", status, leaseAfter)
	}
	var leaseStillValid bool
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT public.assert_timetable_publication_schedule_lease($1,$2::uuid,$3,$4)
	`, scheduleID, claimed.LeaseToken, fixture.schoolID, versionID).Scan(&leaseStillValid); err != nil {
		t.Fatalf("assert stale worker lease after deletion: %v", err)
	}
	if leaseStillValid { t.Fatal("deleted timetable's stale worker lease remained valid") }
	var publicationCount, tombstoneCount int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
		  (SELECT count(*) FROM public.timetable_publications WHERE school_id=$1 AND timetable_version_id=$2),
		  (SELECT count(*) FROM public.timetable_version_archives WHERE school_id=$1 AND timetable_version_id=$2 AND removal_action='deleted')
	`, fixture.schoolID, versionID).Scan(&publicationCount, &tombstoneCount); err != nil {
		t.Fatalf("verify worker did not publish and timetable was tombstoned: %v", err)
	}
	if publicationCount != 0 || tombstoneCount != 1 {
		t.Fatalf("post-delete publication rows=%d tombstones=%d; want 0 and 1", publicationCount, tombstoneCount)
	}
}


// This gated case exercises the V178 delete writer through a separately
// authenticated publisher pool. It must never silently fall back to fixture.pool.
func TestV178DraftTombstoneUsesDedicatedPublisherLoginPostgresIntegration(t *testing.T) {
	if os.Getenv("RUN_POSTGRES_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_POSTGRES_INTEGRATION_TESTS=1 to run PostgreSQL integration tests")
	}
	if strings.TrimSpace(os.Getenv("TIMETABLE_PUBLISHER_DB_USER")) != "school_timetable_publisher" ||
		os.Getenv("TIMETABLE_PUBLISHER_DB_PASSWORD") == "" {
		t.Skip("set dedicated school_timetable_publisher credentials to verify V178 delete boundary")
	}
	if databaseName := envOrDefault("DB_NAME", "school_management_test"); databaseName != "school_management_test" {
		t.Fatalf("unsafe publisher integration database %q; expected school_management_test", databaseName)
	}

	fixture := newStaffLeaveIntegrationFixture(t)
	repo := newTimetablePublicationIntegrationRepository(t, fixture.ctx, fixture.pool)
	if repo.publicationDB == nil {
		t.Fatal("V178 delete repository has no dedicated publisher connection")
	}
	var publisherSessionUser string
	if err := repo.publicationDB.QueryRow(fixture.ctx, "SELECT session_user").Scan(&publisherSessionUser); err != nil {
		t.Fatalf("inspect V178 delete publisher session: %v", err)
	}
	if publisherSessionUser != "school_timetable_publisher" {
		t.Fatalf("V178 delete publisher session_user=%q; want dedicated school_timetable_publisher login", publisherSessionUser)
	}
	var runtimeSessionUser string
	if err := fixture.pool.QueryRow(fixture.ctx, "SELECT session_user").Scan(&runtimeSessionUser); err != nil {
		t.Fatalf("inspect V178 delete runtime fixture session: %v", err)
	}
	if runtimeSessionUser == publisherSessionUser {
		t.Fatalf("runtime fixture and publisher share session identity %q", runtimeSessionUser)
	}

	var startDate, endDate string
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT starts_on::text, ends_on::text
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID).Scan(&startDate, &endDate); err != nil {
		t.Fatalf("load academic-year date window for V178 publisher test: %v", err)
	}
	version, err := NewAcademicRepository(fixture.pool).CreateTimetableVersion(
		fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: fixture.academicYearID, ScopeType: "school_default",
			DayScopeType: "all_week", WeekdayMask: 127, Name: "V178 dedicated publisher delete",
			StartDate: &startDate, EndDate: &endDate,
		},
	)
	if err != nil {
		t.Fatalf("create Draft through runtime repository: %v", err)
	}
	if err := repo.DeleteTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, version.ID); err != nil {
		t.Fatalf("tombstone Draft through dedicated publisher login: %v", err)
	}
	var tombstones, auditEvents int
	if err := fixture.pool.QueryRow(fixture.ctx, `
		SELECT
			(SELECT count(*) FROM public.timetable_version_archives
			 WHERE school_id=$1 AND timetable_version_id=$2 AND removal_action='deleted'),
			(SELECT count(*) FROM public.audit_events
			 WHERE school_id=$1 AND action='school.timetable.version.deleted'
			   AND resource_type='timetable_version' AND resource_id=$2::text)
	`, fixture.schoolID, version.ID).Scan(&tombstones, &auditEvents); err != nil {
		t.Fatalf("verify V178 dedicated-publisher tombstone: %v", err)
	}
	if tombstones != 1 || auditEvents != 1 {
		t.Fatalf("dedicated-publisher deletion tombstones=%d audit_events=%d; want 1 each", tombstones, auditEvents)
	}
}


// Exercise both queue orders against the real worker and delete paths. A
// session-level advisory lock is the deterministic barrier: PostgreSQL confirms
// the first writer is waiting behind this backend before the second is started.
func TestV178DeleteAndClaimedWorkerSerializeBothLockOrdersPostgresIntegration(t *testing.T) {
	for _, order := range []string{"delete-first", "worker-first"} {
		t.Run(order, func(t *testing.T) {
			fixture := newStaffLeaveIntegrationFixture(t)
			ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 60*time.Second)
			defer cancel()

			var today, yearEnd string
			if err := fixture.pool.QueryRow(ctx, `
				SELECT (statement_timestamp() AT TIME ZONE timezone)::date::text,
				       ((statement_timestamp() AT TIME ZONE timezone)::date + INTERVAL '1 year' - INTERVAL '1 day')::date::text
				FROM public.schools WHERE id=$1
			`, fixture.schoolID).Scan(&today, &yearEnd); err != nil {
				t.Fatalf("load school-local worker window: %v", err)
			}
			if _, err := fixture.pool.Exec(ctx, `
				UPDATE public.academic_years SET starts_on=$2::date, ends_on=$3::date
				WHERE id=$1 AND school_id=$4
			`, fixture.academicYearID, today, yearEnd, fixture.schoolID); err != nil {
				t.Fatalf("align disposable academic year with worker date: %v", err)
			}

			versionID := createAutoPublishVersionForScheduleIntegration(t, fixture,
				"V178 worker/delete "+order, today, yearEnd)
			repo := newTimetablePublicationIntegrationRepository(t, ctx, fixture.pool)
			var scheduleID int64
			if err := fixture.pool.QueryRow(ctx, `
				SELECT id FROM public.timetable_publication_schedules
				WHERE school_id=$1 AND timetable_version_id=$2 AND status='scheduled'
				ORDER BY id DESC LIMIT 1
			`, fixture.schoolID, versionID).Scan(&scheduleID); err != nil {
				t.Fatalf("load Auto-publish schedule: %v", err)
			}
			claimed, err := scanTimetablePublicationSchedule(fixture.pool.QueryRow(ctx, `
				SELECT `+timetablePublicationScheduleColumns+`
				FROM public.claim_due_timetable_publication_schedules(1)
				WHERE id=$1
			`, scheduleID))
			if err != nil {
				t.Fatalf("claim Auto-publish worker lease: %v", err)
			}
			if claimed.LeaseToken == "" || claimed.Status != "processing" {
				t.Fatalf("worker claim is not active: %+v", claimed)
			}

			var mutexKey int64
			if err := fixture.pool.QueryRow(ctx,
				"SELECT hashtextextended('school-schedule-write:' || $1::bigint::text,0)",
				fixture.schoolID,
			).Scan(&mutexKey); err != nil {
				t.Fatalf("compute school schedule mutex key: %v", err)
			}
			barrier, err := fixture.pool.Acquire(ctx)
			if err != nil {
				t.Fatalf("acquire advisory barrier connection: %v", err)
			}
			defer barrier.Release()
			if _, err := barrier.Exec(ctx, "SELECT pg_advisory_lock($1)", mutexKey); err != nil {
				t.Fatalf("hold school schedule mutex barrier: %v", err)
			}
			barrierHeld := true
			defer func() {
				if barrierHeld {
					_, _ = barrier.Exec(context.Background(), "SELECT pg_advisory_unlock($1)", mutexKey)
				}
			}()
			var barrierPID int32
			if err := barrier.QueryRow(ctx, "SELECT pg_backend_pid()").Scan(&barrierPID); err != nil {
				t.Fatalf("read barrier backend pid: %v", err)
			}

			workerResult := make(chan error, 1)
			deleteResult := make(chan error, 1)
			startWorker := func() {
				go func() {
					workerResult <- repo.processClaimedTimetablePublicationSchedule(ctx, *claimed)
				}()
			}
			startDelete := func() {
				go func() {
					deleteResult <- repo.DeleteTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, versionID)
				}()
			}

			var firstWriterPID int32
			if order == "delete-first" {
				startDelete()
				waitForPublicationLockWaitBlockedBy(t, ctx, fixture.pool,
					"%pg_advisory_xact_lock%", "advisory", barrierPID, deleteResult)
				firstWriterPID = waitForBackendPIDBlockedBy(t, ctx, fixture.pool, barrierPID, deleteResult)
				startWorker()
				secondWriterPID := waitForBackendPIDBlockedBy(t, ctx, fixture.pool, firstWriterPID, workerResult)
				waitForBackendLockWaitChainedThrough(t, ctx, fixture.pool, secondWriterPID, barrierPID, workerResult)
			} else {
				startWorker()
				waitForPublicationLockWaitBlockedBy(t, ctx, fixture.pool,
					"%pg_advisory_xact_lock%", "advisory", barrierPID, workerResult)
				firstWriterPID = waitForBackendPIDBlockedBy(t, ctx, fixture.pool, barrierPID, workerResult)
				startDelete()
				secondWriterPID := waitForBackendPIDBlockedBy(t, ctx, fixture.pool, firstWriterPID, deleteResult)
				waitForBackendLockWaitChainedThrough(t, ctx, fixture.pool, secondWriterPID, barrierPID, deleteResult)
			}

			if _, err := barrier.Exec(ctx, "SELECT pg_advisory_unlock($1)", mutexKey); err != nil {
				t.Fatalf("release school schedule mutex barrier: %v", err)
			}
			barrierHeld = false

			var workerErr, deleteErr error
			for received := 0; received < 2; received++ {
				select {
				case workerErr = <-workerResult:
				case deleteErr = <-deleteResult:
				case <-ctx.Done():
					t.Fatalf("timed out collecting %s outcomes: %v", order, ctx.Err())
				}
			}
			if deleteErr != nil {
				t.Fatalf("delete failed in %s lock order: %v", order, deleteErr)
			}
			if order == "delete-first" && workerErr != nil {
				t.Fatalf("worker after delete-first should observe cancelled lease and exit cleanly: %v", workerErr)
			}
			if order == "worker-first" && workerErr != nil &&
				!strings.Contains(workerErr.Error(), "lease was lost before completion") {
				t.Fatalf("worker-first returned unexpected completion result: %v", workerErr)
			}

			var publicationCount, tombstoneCount, publishedEvents, withdrawnEvents, activePublications int
			var scheduleStatus string
			if err := fixture.pool.QueryRow(ctx, `
				SELECT
					(SELECT count(*) FROM public.timetable_publications
					 WHERE school_id=$1 AND timetable_version_id=$2),
					(SELECT count(*) FROM public.timetable_version_archives
					 WHERE school_id=$1 AND timetable_version_id=$2 AND removal_action='deleted'),
					(SELECT count(*) FROM public.timetable_publication_lifecycle_events e
					 JOIN public.timetable_publications p ON p.id=e.publication_id AND p.school_id=e.school_id
					 WHERE e.school_id=$1 AND p.timetable_version_id=$2 AND e.event_type='published'),
					(SELECT count(*) FROM public.timetable_publication_lifecycle_events e
					 JOIN public.timetable_publications p ON p.id=e.publication_id AND p.school_id=e.school_id
					 WHERE e.school_id=$1 AND p.timetable_version_id=$2 AND e.event_type='withdrawn'),
					(SELECT count(*) FROM public.timetable_publications p
					 WHERE p.school_id=$1 AND p.timetable_version_id=$2
					   AND NOT EXISTS (
					     SELECT 1 FROM public.timetable_publication_lifecycle_events e
					      WHERE e.school_id=p.school_id AND e.publication_id=p.id AND e.event_type='withdrawn'
					   )),
					(SELECT status FROM public.timetable_publication_schedules WHERE id=$3 AND school_id=$1)
			`, fixture.schoolID, versionID, scheduleID).Scan(
					&publicationCount, &tombstoneCount, &publishedEvents, &withdrawnEvents, &activePublications, &scheduleStatus,
				); err != nil {
				t.Fatalf("inspect serialized worker/delete outcome: %v", err)
			}
			if tombstoneCount != 1 {
				t.Fatalf("%s order tombstone count=%d; want exactly one", order, tombstoneCount)
			}
			if activePublications != 0 {
				t.Fatalf("%s order left %d active publication episodes after deletion", order, activePublications)
			}
			if order == "delete-first" {
				if publicationCount != 0 || publishedEvents != 0 || withdrawnEvents != 0 || scheduleStatus != "cancelled" {
					t.Fatalf("delete-first outcome publication=%d published=%d withdrawn=%d schedule=%q; want no publication and cancelled schedule",
						publicationCount, publishedEvents, withdrawnEvents, scheduleStatus)
				}
			} else if publicationCount == 0 {
				if publishedEvents != 0 || withdrawnEvents != 0 || scheduleStatus != "cancelled" {
					t.Fatalf("worker-claim-first cancelled-before-publish outcome publication=%d published=%d withdrawn=%d schedule=%q",
						publicationCount, publishedEvents, withdrawnEvents, scheduleStatus)
				}
			} else if publicationCount == 1 {
				if publishedEvents != 1 || withdrawnEvents != 1 ||
					(scheduleStatus != "published" && scheduleStatus != "cancelled") {
					t.Fatalf("worker-claim-first publish-then-withdraw outcome publication=%d published=%d withdrawn=%d schedule=%q",
						publicationCount, publishedEvents, withdrawnEvents, scheduleStatus)
				}
			} else {
				t.Fatalf("worker-claim-first publication count=%d; want zero if delete wins or one if worker publishes first", publicationCount)
			}
		})
	}
}
