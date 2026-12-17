package repository

import (
	"context"
	"testing"
	"time"
)

// TestPrincipalAuthorizationLoadsSchoolTimezone verifies the timezone is
// resolved as part of the existing authenticated-principal query, with no
// separate tenant lookup and no authentication failure for unresolved schools.
func TestPrincipalAuthorizationLoadsSchoolTimezone(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	var principalID, schoolID int64
	if err := pool.QueryRow(ctx, `
		SELECT ap.id, u.school_id
		FROM users u
		JOIN auth_principals ap ON ap.id=u.principal_id
		WHERE u.id=$1
	`, actorUserID).Scan(&principalID, &schoolID); err != nil {
		t.Fatalf("load staff principal fixture: %v", err)
	}

	var originalTimezone *string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&originalTimezone); err != nil {
		t.Fatalf("read original school timezone: %v", err)
	}
	defer func() {
		_, _ = pool.Exec(context.Background(), `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, originalTimezone)
	}()

	repo := NewPrincipalAuthorizationRepository(pool)
	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure school timezone fixture: %v", err)
	}
	principal, err := repo.LoadPrincipalForAuthentication(ctx, principalID)
	if err != nil {
		t.Fatalf("load authenticated principal with configured timezone: %v", err)
	}
	if principal.SchoolTimezone == nil || *principal.SchoolTimezone != "Asia/Kolkata" {
		t.Fatalf("authenticated principal timezone = %v, want Asia/Kolkata", principal.SchoolTimezone)
	}

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=NULL WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("make school timezone unresolved: %v", err)
	}
	principal, err = repo.LoadPrincipalForAuthentication(ctx, principalID)
	if err != nil {
		t.Fatalf("unresolved timezone must not block principal authentication: %v", err)
	}
	if principal.SchoolTimezone != nil {
		t.Fatalf("unresolved school timezone must remain nil, got %v", *principal.SchoolTimezone)
	}
}
