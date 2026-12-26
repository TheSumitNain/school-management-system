package repository

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"school-management-system/internal/schooltime"

	"github.com/jackc/pgx/v5"
)

// TestSchoolOnboardingAuditMetadataPostgresIntegration guards the explicit
// PostgreSQL parameter types used by the school-onboarding audit JSON.
// PostgreSQL cannot infer the types of uncast parameters passed to
// jsonb_build_object when the arguments have no other type context.
func TestSchoolOnboardingAuditMetadataPostgresIntegration(t *testing.T) {
	_, pool, _ := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var metadata string
	if err := pool.QueryRow(ctx, `
		SELECT jsonb_build_object(
			'school_code', $1::text,
			'school_admin_principal_id', $2::bigint
		)::text
	`, "ONBOARDING-TEST", int64(12345)).Scan(&metadata); err != nil {
		t.Fatalf("build school onboarding audit metadata: %v", err)
	}

	if !strings.Contains(metadata, `"school_code": "ONBOARDING-TEST"`) ||
		!strings.Contains(metadata, `"school_admin_principal_id": 12345`) {
		t.Fatalf("unexpected school onboarding audit metadata: %s", metadata)
	}
}

// TestListPlatformSchoolsPostgresIntegration verifies the repository-level
// Platform Admin permission check and the school directory query against the
// migrated integration database. It is read-only and creates no fixtures.
func TestListPlatformSchoolsPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var platformAdminPrincipalID int64
	err := pool.QueryRow(ctx, `
		SELECT ap.id
		  FROM platform_admin_accounts pa
		  JOIN auth_principals ap ON ap.id = pa.principal_id
		  JOIN principal_roles pr ON pr.principal_id = ap.id AND pr.revoked_at IS NULL
		  JOIN roles r ON r.id = pr.role_id
		  JOIN role_permissions rp ON rp.role_id = r.id
		  JOIN permissions p ON p.id = rp.permission_id
		 WHERE ap.principal_type = 'platform_admin'
		   AND ap.status = 'active'
		   AND r.role_key = 'platform_admin'
		   AND r.scope_type = 'platform'
		   AND r.is_system = TRUE
		   AND p.permission_key = 'platform.schools.read'
		   AND p.scope_type = 'platform'
		   AND p.is_active = TRUE
		 LIMIT 1
	`).Scan(&platformAdminPrincipalID)
	if errors.Is(err, pgx.ErrNoRows) {
		t.Skip("no active Platform Admin with platform.schools.read exists in the integration database")
	}
	if err != nil {
		t.Fatalf("find authorized Platform Admin fixture: %v", err)
	}

	var fixtureSchoolID, staffPrincipalID int64
	if err := pool.QueryRow(ctx, `
		SELECT school_id, principal_id
		  FROM users
		 WHERE id = $1
	`, actorUserID).Scan(&fixtureSchoolID, &staffPrincipalID); err != nil {
		t.Fatalf("load existing school/staff fixture: %v", err)
	}

	repo := NewSchoolOnboardingRepository(pool)
	schools, err := repo.ListPlatformSchools(ctx, platformAdminPrincipalID)
	if err != nil {
		t.Fatalf("authorized Platform Admin school listing failed: %v", err)
	}
	foundFixtureSchool := false
	for _, school := range schools {
		if school.ID == fixtureSchoolID {
			foundFixtureSchool = true
			if school.CreatedAt.IsZero() {
				t.Fatal("school listing omitted created_at")
			}
			if school.TimezoneConfigured != (school.Timezone != nil && *school.Timezone != "") {
				t.Fatalf("timezone_configured=%v does not match timezone=%v", school.TimezoneConfigured, school.Timezone)
			}
            expectedTimezoneValid := school.Timezone != nil && schooltime.ValidateIdentifier(*school.Timezone) == nil
            var postgresTimezoneValid bool
			if err := pool.QueryRow(ctx, `SELECT $1::text IS NOT NULL AND EXISTS (SELECT 1 FROM pg_timezone_names WHERE name=$1)`, school.Timezone).Scan(&postgresTimezoneValid); err != nil {
				t.Fatalf("verify fixture timezone against PostgreSQL catalog: %v", err)
			}
			expectedTimezoneValid = expectedTimezoneValid && postgresTimezoneValid
			if school.TimezoneValid != expectedTimezoneValid {
				t.Fatalf("timezone_valid=%v, Go and PostgreSQL validators say %v (timezone=%v)", school.TimezoneValid, expectedTimezoneValid, school.Timezone)
			}
			break
		}
	}
	if !foundFixtureSchool {
		t.Fatalf("school directory did not include fixture school %d", fixtureSchoolID)
	}

	if _, err := repo.ListPlatformSchools(ctx, staffPrincipalID); !errors.Is(err, ErrPlatformSchoolListDenied) {
		t.Fatalf("School staff listing error = %v, want ErrPlatformSchoolListDenied", err)
	}
}


// TestUpdateSchoolTimezonePostgresIntegration verifies confirmation, row-locked
// update, permission enforcement, and atomic audit metadata in PostgreSQL.
func TestUpdateSchoolTimezonePostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var actorID, schoolID int64
	err := pool.QueryRow(ctx, `
		SELECT ap.id, u.school_id
		FROM users u
		JOIN auth_principals ap ON ap.id=u.principal_id
		WHERE u.id=$1
	`, actorUserID).Scan(&actorID, &schoolID)
	if err != nil { t.Fatalf("load staff and school fixture: %v", err) }

	var platformAdminID int64
	err = pool.QueryRow(ctx, `
		SELECT ap.id
		FROM platform_admin_accounts pa
		JOIN auth_principals ap ON ap.id=pa.principal_id
		JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		JOIN roles r ON r.id=pr.role_id
		JOIN role_permissions rp ON rp.role_id=r.id
		JOIN permissions p ON p.id=rp.permission_id
		WHERE ap.status='active' AND p.permission_key='platform.schools.update'
		  AND p.scope_type='platform' AND p.is_active=TRUE
		LIMIT 1
	`).Scan(&platformAdminID)
	if errors.Is(err, pgx.ErrNoRows) { t.Skip("no active Platform Admin fixture with platform.schools.update") }
	if err != nil { t.Fatalf("find authorized Platform Admin fixture: %v", err) }

	var originalTimezone *string
	if err := pool.QueryRow(ctx,`SELECT timezone FROM schools WHERE id=$1`,schoolID).Scan(&originalTimezone); err != nil {
		t.Fatalf("read original school timezone: %v",err)
	}
	defer func(){ _,_ = pool.Exec(context.Background(),`UPDATE schools SET timezone=$2 WHERE id=$1`,schoolID,originalTimezone) }()
	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone=NULL WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("restore unresolved school state for initial configuration: %v", err)
	}

	repo := NewSchoolOnboardingRepository(pool)
	first, err := repo.UpdateSchoolTimezone(ctx,platformAdminID,schoolID,"Asia/Kolkata","Initial timezone configuration for integration test",nil,false)
	if err != nil { t.Fatalf("configure unresolved school timezone: %v",err) }
	if !first.Changed || first.Timezone!="Asia/Kolkata" { t.Fatalf("unexpected initial timezone update: %+v",first) }

	expectedTimezone := "Asia/Kolkata"
	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Europe/London' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("simulate concurrent timezone change: %v", err)
	}
	if _, err := repo.UpdateSchoolTimezone(ctx, platformAdminID, schoolID, "Asia/Dubai", "Stale timezone approval must be rejected", &expectedTimezone, true); !errors.Is(err, ErrPlatformSchoolTimezoneStateChanged) {
		t.Fatalf("stale timezone approval error=%v, want ErrPlatformSchoolTimezoneStateChanged", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("restore expected timezone for confirmation test: %v", err)
	}

	if _,err:=repo.UpdateSchoolTimezone(ctx,platformAdminID,schoolID,"Asia/Dubai","Approved timezone change for integration test",&expectedTimezone,false); !errors.Is(err,ErrPlatformSchoolTimezoneConfirmationRequired) {
		t.Fatalf("existing timezone change without confirmation error=%v",err)
	}
	var stillConfigured string
	if err:=pool.QueryRow(ctx,`SELECT timezone FROM schools WHERE id=$1`,schoolID).Scan(&stillConfigured);err!=nil || stillConfigured!="Asia/Kolkata" {
		t.Fatalf("unconfirmed update changed timezone: value=%q err=%v",stillConfigured,err)
	}

	second,err:=repo.UpdateSchoolTimezone(ctx,platformAdminID,schoolID,"Asia/Dubai","Approved timezone change for integration test",&expectedTimezone,true)
	if err!=nil { t.Fatalf("confirmed timezone change: %v",err) }
	if !second.Changed || second.PreviousTimezone==nil || *second.PreviousTimezone!="Asia/Kolkata" || second.Timezone!="Asia/Dubai" {
		t.Fatalf("unexpected confirmed timezone update: %+v",second)
	}

	var auditCount int
	if err:=pool.QueryRow(ctx,`
		SELECT COUNT(*) FROM audit_events
		WHERE actor_principal_id=$1 AND school_id=$2
		  AND action='platform.school.timezone.updated'
		  AND metadata->>'previous_timezone'='Asia/Kolkata'
		  AND metadata->>'new_timezone'='Asia/Dubai'
		  AND metadata->>'reason'='Approved timezone change for integration test'
	`,platformAdminID,schoolID).Scan(&auditCount);err!=nil || auditCount!=1 {
		t.Fatalf("expected one atomic timezone audit event, count=%d err=%v",auditCount,err)
	}

	if _,err:=repo.UpdateSchoolTimezone(ctx,actorID,schoolID,"Asia/Kolkata","Unauthorized attempt by staff actor",&expectedTimezone,true); !errors.Is(err,ErrPlatformSchoolTimezoneUpdateDenied) {
		t.Fatalf("staff timezone update error=%v, want denied",err)
	}
}


// TestPlatformTimezoneUpdateWaitsForDateSensitiveSchoolOperationPostgresIntegration
// exercises the real Platform Admin repository update while another transaction
// holds the same school FOR SHARE lock acquired by timezone-aware operations
// such as DisableStaffAccount. The update must wait rather than changing the
// calendar underneath an in-flight tenant operation.
func TestPlatformTimezoneUpdateWaitsForDateSensitiveSchoolOperationPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	var schoolID int64
	if err := pool.QueryRow(ctx, `SELECT school_id FROM users WHERE id=$1`, actorUserID).Scan(&schoolID); err != nil {
		t.Fatalf("load integration school: %v", err)
	}

	var platformAdminID int64
	err := pool.QueryRow(ctx, `
		SELECT ap.id
		  FROM platform_admin_accounts pa
		  JOIN auth_principals ap ON ap.id=pa.principal_id
		  JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
		  JOIN roles r ON r.id=pr.role_id
		  JOIN role_permissions rp ON rp.role_id=r.id
		  JOIN permissions p ON p.id=rp.permission_id
		 WHERE ap.status='active'
		   AND r.role_key='platform_admin' AND r.scope_type='platform' AND r.is_system=TRUE
		   AND p.permission_key='platform.schools.update' AND p.scope_type='platform' AND p.is_active=TRUE
		 LIMIT 1
	`).Scan(&platformAdminID)
	if errors.Is(err, pgx.ErrNoRows) {
		t.Skip("no active Platform Admin fixture with platform.schools.update")
	}
	if err != nil {
		t.Fatalf("find authorized Platform Admin fixture: %v", err)
	}

	var originalTimezone *string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&originalTimezone); err != nil {
		t.Fatalf("read original school timezone: %v", err)
	}
	defer func() {
		if _, restoreErr := pool.Exec(context.Background(), `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, originalTimezone); restoreErr != nil {
			t.Errorf("restore integration school timezone: %v", restoreErr)
		}
	}()

	if _, err := pool.Exec(ctx, `UPDATE schools SET timezone='Asia/Kolkata' WHERE id=$1`, schoolID); err != nil {
		t.Fatalf("configure integration school timezone: %v", err)
	}

	operationTx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin date-sensitive school operation: %v", err)
	}
	if err := lockAndVerifySchoolTimezone(ctx, operationTx, schoolID, "Asia/Kolkata"); err != nil {
		_ = operationTx.Rollback(ctx)
		t.Fatalf("date-sensitive operation failed to hold school timezone: %v", err)
	}

	expectedTimezone := "Asia/Kolkata"
	resultCh := make(chan error, 1)
	go func() {
		_, updateErr := NewSchoolOnboardingRepository(pool).UpdateSchoolTimezone(
			ctx,
			platformAdminID,
			schoolID,
			"Asia/Dubai",
			"Concurrency integration test",
			&expectedTimezone,
			true,
		)
		resultCh <- updateErr
	}()

	// Observe PostgreSQL's actual lock wait rather than relying on a sleep:
	// the repository connection must reach its school-row SELECT ... FOR UPDATE
	// and be blocked by the tenant transaction's FOR SHARE lock.
	lockWaitDeadline := time.NewTimer(5 * time.Second)
	defer lockWaitDeadline.Stop()
	lockWaitTicker := time.NewTicker(10 * time.Millisecond)
	defer lockWaitTicker.Stop()
	waitingOnSchoolLock := false
	for !waitingOnSchoolLock {
		select {
		case updateErr := <-resultCh:
			_ = operationTx.Rollback(ctx)
			t.Fatalf("Platform Admin timezone update returned before shared lock released: %v", updateErr)
		case <-lockWaitDeadline.C:
			_ = operationTx.Rollback(ctx)
			t.Fatal("Platform Admin timezone update never appeared in PostgreSQL waiting on a lock")
		case <-lockWaitTicker.C:
			if err := pool.QueryRow(ctx, `
				SELECT EXISTS (
					SELECT 1
					  FROM pg_stat_activity
					 WHERE datname=current_database()
					   AND wait_event_type='Lock'
					   AND position('SELECT timezone FROM schools' in query)>0
					   AND position('FOR UPDATE' in query)>0
				)
			`).Scan(&waitingOnSchoolLock); err != nil {
				_ = operationTx.Rollback(ctx)
				t.Fatalf("observe Platform Admin PostgreSQL lock wait: %v", err)
			}
		}
	}

	if err := operationTx.Commit(ctx); err != nil {
		t.Fatalf("commit date-sensitive operation and release timezone lock: %v", err)
	}

	select {
	case updateErr := <-resultCh:
		if updateErr != nil {
			t.Fatalf("Platform Admin timezone update failed after shared lock release: %v", updateErr)
		}
	case <-ctx.Done():
		t.Fatalf("Platform Admin timezone update did not resume after shared lock release: %v", ctx.Err())
	}

	var finalTimezone string
	if err := pool.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1`, schoolID).Scan(&finalTimezone); err != nil {
		t.Fatalf("read timezone after serialized update: %v", err)
	}
	if finalTimezone != "Asia/Dubai" {
		t.Fatalf("timezone after serialized update=%q, want Asia/Dubai", finalTimezone)
	}
}
