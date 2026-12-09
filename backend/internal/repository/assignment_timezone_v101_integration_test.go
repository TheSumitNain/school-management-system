package repository

import (
	"context"
	"strings"
	"testing"
)

func TestAssignmentGuardsUseAffectedSchoolTimezoneV101PostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx := context.Background()

	checks := []struct {
		name, signature string
	}{
		{"weekly timetable assignment guard", "public.guard_v88_timetable_assignment_effective_range()"},
		{"future substitution dependency guard", "public.guard_v93_teacher_assignment_future_substitutions()"},
		{"teacher-subject assignment date default", "public.validate_v87_teacher_subject_assignment_dates()"},
		{"class in-charge assignment date default", "public.validate_v89_class_incharge_effective_dates()"},
	}
	for _, check := range checks {
		t.Run(check.name, func(t *testing.T) {
			var definition string
			if err := pool.QueryRow(ctx, `SELECT pg_get_functiondef($1::regprocedure)`, check.signature).Scan(&definition); err != nil {
				t.Fatalf("read %s: %v", check.name, err)
			}
			if !strings.Contains(definition, "school_local_date") || !strings.Contains(definition, "FOR SHARE") || strings.Contains(definition, "Asia/Kolkata") {
				t.Fatalf("%s must lock and resolve the affected school's configured timezone, got %q", check.name, definition)
			}
		})
	}
}
