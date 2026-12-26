package repository

import (
	"context"
	"strings"
	"testing"
	"time"
)

// V112 moves the legacy users.status guard to the configured school calendar.
func TestStaffSubstitutionLoginGuardUsesSchoolTimezonePostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	var definition string
	if err := pool.QueryRow(ctx, `
		SELECT pg_get_functiondef('public.guard_v60_substitution_login_lifecycle()'::regprocedure)
	`).Scan(&definition); err != nil {
		t.Fatalf("read substitution login lifecycle guard: %v", err)
	}
	for _, required := range []string{"lock_school_timezone_row", "school_local_date"} {
		if !strings.Contains(definition, required) {
			t.Fatalf("substitution login guard must use %s; definition: %s", required, definition)
		}
	}
	if strings.Contains(definition, "Asia/Kolkata") || strings.Contains(definition, "CURRENT_DATE") {
		t.Fatalf("substitution login guard must not use a fixed/session calendar date; definition: %s", definition)
	}
}
