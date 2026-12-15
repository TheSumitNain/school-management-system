package repository

import (
	"testing"
)

func TestTimetableVersionDraftMetadataCreateListAndRevisionPostgresIntegration(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)

	first, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 0,
		Name: "Regular",
	})
	if err != nil { t.Fatalf("create first school-default version: %v", err) }
	if first.RevisionNumber != 1 || first.Status != "draft" || first.ScopeType != "school_default" || first.WeekdayMask != 127 {
		t.Fatalf("unexpected first version metadata: %+v", first)
	}

	second, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "all_week",
		WeekdayMask: 127,
		Priority: 5,
		Name: "Regular revised",
	})
	if err != nil { t.Fatalf("create second school-default version: %v", err) }
	if second.RevisionNumber != 2 {
		t.Fatalf("second revision=%d, want 2", second.RevisionNumber)
	}

	selected, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, CreateTimetableVersionInput{
		AcademicYearID: fixture.academicYearID,
		ScopeType: "school_default",
		DayScopeType: "selected_weekdays",
		WeekdayMask: 32,
		Priority: 10,
		Name: "Saturday",
	})
	if err != nil { t.Fatalf("create selected-weekday version: %v", err) }
	if selected.RevisionNumber != 1 || selected.WeekdayMask != 32 || selected.DayScopeType != "selected_weekdays" {
		t.Fatalf("unexpected selected-weekday version: %+v", selected)
	}

	items, err := repo.ListTimetableVersions(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, fixture.academicYearID)
	if err != nil { t.Fatalf("list timetable versions: %v", err) }
	if len(items) != 3 { t.Fatalf("version list returned %d rows, want 3", len(items)) }
	seen := map[int64]bool{}
	for _, item := range items { seen[item.ID] = true }
	if !seen[first.ID] || !seen[second.ID] || !seen[selected.ID] {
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
	if auditCount != 3 { t.Fatalf("version creation audit count=%d, want 3", auditCount) }
}

func TestTimetableVersionCreateRejectsInvalidScopeAndWeekdayMask(t *testing.T) {
	fixture := newStaffLeaveIntegrationFixture(t)
	repo := NewAcademicRepository(fixture.pool)
	sectionID := int64(10)
	cases := []CreateTimetableVersionInput{
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", SectionID:&sectionID, DayScopeType:"all_week", WeekdayMask:127, Name:"Invalid default"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"section_override", DayScopeType:"all_week", WeekdayMask:127, Name:"Missing section"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", DayScopeType:"selected_weekdays", WeekdayMask:127, Name:"Invalid all-days mask"},
		{AcademicYearID: fixture.academicYearID, ScopeType:"school_default", DayScopeType:"selected_weekdays", WeekdayMask:0, Name:"Empty weekday mask"},
	}
	for i, input := range cases {
		if _, err := repo.CreateTimetableVersion(fixture.ctx, fixture.adminPrincipalID, fixture.schoolID, input); err != ErrInvalidTimetableInput {
			t.Fatalf("invalid input case %d error=%v, want ErrInvalidTimetableInput", i+1, err)
		}
	}
}
