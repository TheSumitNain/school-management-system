package repository

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestV143RejectsDuplicatePendingPublicationScopeDatePostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(fixture.ctx), 45*time.Second)
	defer cancel()

	repo := NewAcademicRepository(fixture.pool)
	createVersion := func(name, dayScope string, weekdayMask int) int64 {
		t.Helper()
		version, err := repo.CreateTimetableVersion(ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
			AcademicYearID: fixture.academicYearID,
			ScopeType:      "school_default",
			DayScopeType:   dayScope,
			WeekdayMask:    weekdayMask,
			Priority:       0,
			Name:           fmt.Sprintf("%s %d", name, time.Now().UnixNano()),
		})
		if err != nil {
			t.Fatalf("create %s draft: %v", name, err)
		}
		return version.ID
	}

	firstVersionID := createVersion("V143 first chain", "all_week", 127)
	conflictingVersionID := createVersion("V143 conflicting chain", "all_week", 127)
	differentWeekdayVersionID := createVersion("V143 different weekday chain", "selected_weekdays", 1)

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
	if err := insertSchedule(firstVersionID, "V143 first scheduled chain"); err != nil {
		t.Fatalf("insert first pending schedule: %v", err)
	}

	err := insertSchedule(conflictingVersionID, "V143 duplicate chain date")
	if err == nil || !strings.Contains(strings.ToLower(err.Error()), "already scheduled for this publication scope and effective date") {
		t.Fatalf("duplicate pending scope/date error=%v, want explicit scope/date conflict", err)
	}

	// Different weekday masks are separate resolver chains and remain schedulable.
	if err := insertSchedule(differentWeekdayVersionID, "V143 separate weekday chain"); err != nil {
		t.Fatalf("different weekday chain was incorrectly rejected: %v", err)
	}
}
