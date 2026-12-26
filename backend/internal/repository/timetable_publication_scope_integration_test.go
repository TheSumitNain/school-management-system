package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestV157DatabaseRejectsSelectedWeekdayTimetableDraftPostgresIntegration(t *testing.T) {
	fixture:=newStaffLeaveIntegrationFixture(t)
	ctx,cancel:=context.WithTimeout(context.WithoutCancel(fixture.ctx),30*time.Second)
	defer cancel()
	var yearStart,yearEnd string
	if err:=fixture.pool.QueryRow(ctx,`
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`,fixture.academicYearID,fixture.schoolID).Scan(&yearStart,&yearEnd);err!=nil {
		t.Fatalf("load school year dates: %v",err)
	}
	tx,err:=fixture.pool.Begin(ctx)
	if err!=nil { t.Fatalf("begin V157 scope rejection fixture: %v",err) }
	defer func(){ _=tx.Rollback(ctx) }()
	if err:=lockAcademicScheduleWrite(ctx,tx,fixture.schoolID);err!=nil {
		t.Fatalf("lock school schedule for V157 scope rejection fixture: %v",err)
	}
	var createdID int64
	err=tx.QueryRow(ctx,`
		SELECT id FROM public.create_timetable_version_draft(
			$1::BIGINT,$2::BIGINT,$3::BIGINT,'school_default'::TEXT,NULL::BIGINT,
			'selected_weekdays'::TEXT,1::SMALLINT,0::INTEGER,$4::TEXT,$5::DATE,$6::DATE,FALSE
		)
	`,fixture.adminPrincipalID,fixture.schoolID,fixture.academicYearID,
		fmt.Sprintf("V157 invalid scope %d",time.Now().UnixNano()),yearStart,yearEnd).Scan(&createdID)
	if err==nil {
		t.Fatalf("database created unsupported selected-weekday timetable draft %d",createdID)
	}
	if !strings.Contains(strings.ToLower(err.Error()),"only school default + all week timetable versions are supported") {
		t.Fatalf("unsupported scope database error=%v; want V157 school-wide scope guard",err)
	}
}
