package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestV155RejectsScheduleWhenAutoPublishIsOffPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()

	repo := NewAcademicRepository(fixture.pool)
	var yearStart, yearEnd string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT to_char(starts_on,'YYYY-MM-DD'),to_char(ends_on,'YYYY-MM-DD')
		FROM public.academic_years WHERE id=$1 AND school_id=$2
	`, fixture.academicYearID, fixture.schoolID).Scan(&yearStart, &yearEnd); err != nil {
		t.Fatalf("load publication schedule fixture date range: %v", err)
	}
	createVersion := func(name, dayScope string, weekdayMask int) int64 {
		t.Helper()
		version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		SchoolStartAt: timetableTestStringPointer("08:30"),
		SchoolEndAt: timetableTestStringPointer("14:00"),
			AcademicYearID: fixture.academicYearID,
			ScopeType:      "school_default",
			DayScopeType:   dayScope,
			WeekdayMask:    weekdayMask,
			Priority:       0,
			Name:           fmt.Sprintf("%s %d", name, time.Now().UnixNano()),
			StartDate:      &yearStart,
			EndDate:        &yearEnd,
		})
		if err != nil {
			t.Fatalf("create %s draft: %v", name, err)
		}
		return version.ID
	}

	firstVersionID := createVersion("V155 Auto-publish OFF", "all_week", 127)

	var timezone, today string
	if err := fixture.pool.QueryRow(ctx, `
		SELECT timezone,(statement_timestamp() AT TIME ZONE timezone)::date::text
		FROM public.schools WHERE id=$1
	`, fixture.schoolID).Scan(&timezone, &today); err != nil {
		t.Fatalf("load school timezone and local date: %v", err)
	}

	insertSchedule := func(versionID int64, reason string) error {
		_, err := fixture.pool.Exec(ctx, `
			INSERT INTO public.timetable_publication_schedules
				(school_id,academic_year_id,timetable_version_id,actor_principal_id,
				 effective_from,school_timezone,reason,status)
			VALUES($1,$2,$3,$4,$5::date,$6,$7,'scheduled')
		`, fixture.schoolID, fixture.academicYearID, versionID, fixture.adminPrincipalID, today, timezone, reason)
		return err
	}
	err := insertSchedule(firstVersionID, "V155 Auto-publish OFF must not schedule")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "auto-publish is off") {
		t.Fatalf("schedule with Auto-publish OFF error=%v, want explicit Auto-publish OFF rejection", err)
	}

}
