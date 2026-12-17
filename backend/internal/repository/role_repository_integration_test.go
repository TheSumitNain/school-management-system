package repository

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"
	"time"

	"school-management-system/internal/models"

	"github.com/jackc/pgx/v5"
)

// TestRoleRepositoryAdministrationPostgresIntegration exercises the role,
// delegation, permission-grant, override, and staff-role repository workflows.
// Every write runs inside one outer transaction and is rolled back, including
// audit rows and a temporary Platform Admin bootstrap when one is required.
func TestRoleRepositoryAdministrationPostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	ctx, err := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if err != nil { t.Fatalf("attach school calendar: %v", err) }

	var hasV16 bool
	if err := pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public'
			  AND table_name = 'role_permissions'
			  AND column_name = 'delegation_id'
		) AND EXISTS (
			SELECT 1 FROM information_schema.columns
			WHERE table_schema = 'public'
			  AND table_name = 'user_permission_overrides'
			  AND column_name = 'delegation_id'
		)
	`).Scan(&hasV16); err != nil {
		t.Fatalf("detect V16 exact delegation schema: %v", err)
	}
	if !hasV16 {
		t.Skip("V16 exact delegation linkage is not applied; apply migrations to school_management_test before running this integration test")
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin rollback-scoped role repository test: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var actorPrincipalID, schoolID int64
	if err := tx.QueryRow(ctx, `
		SELECT principal_id, school_id
		  FROM users
		 WHERE id = $1
	`, actorUserID).Scan(&actorPrincipalID, &schoolID); err != nil {
		t.Fatalf("load School Admin fixture identity: %v", err)
	}

	// Use an existing authorized Platform Admin when available. If this test
	// database has never been bootstrapped, create one only inside tx so the
	// deferred rollback leaves no permanent administrator behind.
	var platformAdminPrincipalID int64
	err = tx.QueryRow(ctx, `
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
		   AND p.permission_key = 'platform.permissions.delegate'
		   AND p.scope_type = 'platform'
		   AND p.is_active = TRUE
		 LIMIT 1
	`).Scan(&platformAdminPrincipalID)
	if errors.Is(err, pgx.ErrNoRows) {
		var anyBootstrapExists bool
		if checkErr := tx.QueryRow(ctx, `
			SELECT EXISTS (SELECT 1 FROM platform_admin_accounts)
			    OR EXISTS (
			        SELECT 1
			          FROM principal_roles pr
			          JOIN roles r ON r.id = pr.role_id
		         WHERE r.principal_type = 'platform_admin'
		           AND r.scope_type = 'platform'
		           AND r.role_key = 'platform_admin'
		    )
		`).Scan(&anyBootstrapExists); checkErr != nil {
			t.Fatalf("check existing Platform Admin bootstrap state: %v", checkErr)
		}
		if anyBootstrapExists {
			t.Skip("Platform Admin bootstrap exists but no active administrator has platform.permissions.delegate")
		}
		platformAdminPrincipalID, err = NewPlatformAdminRepository(pool).bootstrapFirstInTx(
			ctx, tx,
			fmt.Sprintf("role-repository-%d@example.invalid", time.Now().UnixNano()),
			"integration-test-password-hash",
		)
	}
	if err != nil {
		t.Fatalf("resolve rollback-scoped Platform Admin actor: %v", err)
	}

	var schoolAdminRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT id
		  FROM roles
		 WHERE school_id = $1
		   AND principal_type = 'staff'
		   AND scope_type = 'school'
		   AND role_key = 'school_admin'
		   AND is_system = TRUE
	`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load V13-provisioned School Admin role: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, actorPrincipalID, schoolAdminRoleID, platformAdminPrincipalID); err != nil {
		t.Fatalf("assign temporary School Admin fixture role: %v", err)
	}

	// The system role's provisioned substitution permissions must survive the
	// runtime School Admin permission allowlist as well as the database grant.
	effectivePermissions, err := NewPrincipalAuthorizationRepository(tx).LoadEffectivePermissions(ctx, &models.AuthPrincipal{
		ID: actorPrincipalID, Type: "staff", SchoolID: schoolID,
	})
	if err != nil {
		t.Fatalf("load effective School Admin permissions: %v", err)
	}
	permissionSet := make(map[string]bool, len(effectivePermissions))
	for _, permission := range effectivePermissions {
		permissionSet[permission] = true
	}
	for _, permission := range []string{
		"staff.attendance.read", "staff.attendance.mark", "staff.attendance.update_same_day", "staff.attendance.correct_past",
		"staff.leave.read", "staff.leave.manage_requests", "staff.leave.decide",
		"staff.holidays.read", "staff.holidays.manage",
		"staff.substitutions.read", "staff.substitutions.manage",
		"timetable.read", "timetable.manage",
	} {
		if !permissionSet[permission] {
			t.Errorf("School Admin effective permissions are missing %q", permission)
		}
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var targetPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active')
		RETURNING principal_id
	`, schoolID, "role-target-"+suffix, "integration-test-password-hash").Scan(&targetPrincipalID); err != nil {
		t.Fatalf("create target staff fixture: %v", err)
	}

	// pgx.Tx implements repositoryDB. Repository-owned Begin calls therefore
	// create savepoints, and their commits remain inside this rollback boundary.
	repo := NewRoleRepository(tx)

	customRoleKey := "custom_test_" + suffix
	customRole, err := repo.CreateCustomRole(ctx, actorPrincipalID, schoolID, customRoleKey, "Integration Custom Role")
	if err != nil {
		t.Fatalf("authorized custom role creation failed: %v", err)
	}
	if customRole == nil || customRole.ID <= 0 || customRole.RoleKey != customRoleKey || customRole.IsSystem {
		t.Fatalf("unexpected custom role: %+v", customRole)
	}
	if _, err := repo.CreateCustomRole(ctx, actorPrincipalID, schoolID, customRoleKey, "Duplicate Custom Role"); !errors.Is(err, ErrRoleNameTaken) {
		t.Fatalf("duplicate custom role error = %v, want ErrRoleNameTaken", err)
	}
	grantFailureRole, err := repo.CreateCustomRole(ctx, actorPrincipalID, schoolID, "audit_failure_grant_"+suffix, "Audit Failure Grant Role")
	if err != nil { t.Fatalf("create isolated role for permission-grant audit rollback: %v", err) }

	roles, err := repo.ListSchoolRoles(ctx, actorPrincipalID, schoolID)
	if err != nil {
		t.Fatalf("authorized school role listing failed: %v", err)
	}
	foundCustomRole := false
	for _, role := range roles {
		if role.ID == customRole.ID {
			foundCustomRole = true
		}
	}
	if !foundCustomRole {
		t.Fatalf("custom role %d missing from school role listing", customRole.ID)
	}
	if _, err := repo.ListSchoolRoles(ctx, targetPrincipalID, schoolID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("non-admin school role listing error = %v, want ErrRolePermissionDenied", err)
	}

	permissions, err := repo.ListSchoolPermissions(ctx)
	if err != nil {
		t.Fatalf("school permission catalogue listing failed: %v", err)
	}
	foundBasicStudentPermission := false
	for _, permission := range permissions {
		if permission.Key == "students.read_basic" && permission.Delegable {
			foundBasicStudentPermission = true
		}
	}
	if !foundBasicStudentPermission {
		t.Fatal("active delegable students.read_basic permission missing from catalogue")
	}

	roleDelegation, err := repo.GrantSchoolPermissionDelegation(
		ctx, platformAdminPrincipalID, schoolID, "students.read_basic", true, false,
	)
	if err != nil {
		t.Fatalf("authorized Platform Admin delegation grant failed: %v", err)
	}
	if roleDelegation.ID <= 0 || roleDelegation.PermissionKey != "students.read_basic" || !roleDelegation.CanAssignToRoles {
		t.Fatalf("unexpected role delegation: %+v", roleDelegation)
	}
	if _, err := repo.GrantSchoolPermissionDelegation(
		ctx, platformAdminPrincipalID, schoolID, "students.read_basic", true, false,
	); !errors.Is(err, ErrDelegationAlreadyActive) {
		t.Fatalf("duplicate active delegation error = %v, want ErrDelegationAlreadyActive", err)
	}

	overrideDelegation, err := repo.GrantSchoolPermissionDelegation(
		ctx, platformAdminPrincipalID, schoolID, "homework.create", false, true,
	)
	if err != nil {
		t.Fatalf("authorized user-override delegation grant failed: %v", err)
	}

	// A School Admin cannot add delegated authority to their own principal,
	// either through a role assignment or a direct permission override.
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, actorPrincipalID, customRole.ID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("self role assignment error = %v, want ErrRolePermissionDenied", err)
	}
	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, actorPrincipalID, customRole.ID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("self role revocation error = %v, want ErrRolePermissionDenied", err)
	}
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, actorPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "self-escalation prevention test",
	); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("self permission override error = %v, want ErrRolePermissionDenied", err)
	}
	if err := repo.DeleteStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, actorPrincipalID, "homework.create",
	); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("self permission override deletion error = %v, want ErrRolePermissionDenied", err)
	}

	// Database triggers must also reject direct SQL self-escalation attempts,
	// not only calls that pass through RoleRepository.
	roleSavepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("begin direct self-role-assignment guard savepoint: %v", err)
	}
	_, directRoleErr := roleSavepoint.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $1)
	`, actorPrincipalID, customRole.ID)
	if directRoleErr == nil {
		_ = roleSavepoint.Rollback(ctx)
		t.Fatal("database allowed a principal to assign a role to itself")
	}
	if rollbackErr := roleSavepoint.Rollback(ctx); rollbackErr != nil {
		t.Fatalf("rollback direct self-role-assignment savepoint: %v", rollbackErr)
	}

	overrideSavepoint, err := tx.Begin(ctx)
	if err != nil {
		t.Fatalf("begin direct self-override guard savepoint: %v", err)
	}
	_, directOverrideErr := overrideSavepoint.Exec(ctx, `
		INSERT INTO user_permission_overrides
		    (principal_id, school_id, permission_id, effect, reason, granted_by, delegation_id)
		SELECT $1, $2, p.id, 'allow', 'direct SQL self-escalation test', $1, d.id
		FROM permissions p
		JOIN role_permission_delegations d
		  ON d.id = $3 AND d.school_id = $2 AND d.permission_id = p.id
		WHERE p.permission_key = 'homework.create'
	`, actorPrincipalID, schoolID, overrideDelegation.ID)
	if directOverrideErr == nil {
		_ = overrideSavepoint.Rollback(ctx)
		t.Fatal("database allowed a principal to grant a permission override to itself")
	}
	if rollbackErr := overrideSavepoint.Rollback(ctx); rollbackErr != nil {
		t.Fatalf("rollback direct self-override guard savepoint: %v", rollbackErr)
	}

	delegations, err := repo.ListSchoolPermissionDelegations(ctx, actorPrincipalID, schoolID)
	if err != nil {
		t.Fatalf("authorized school delegation listing failed: %v", err)
	}
	if len(delegations) != 2 {
		t.Fatalf("active delegation count = %d, want 2: %+v", len(delegations), delegations)
	}

	platformDelegations, err := repo.ListPlatformSchoolPermissionDelegations(ctx, platformAdminPrincipalID, schoolID)
	if err != nil {
		t.Fatalf("authorized Platform Admin delegation listing failed: %v", err)
	}
	if len(platformDelegations) != 2 {
		t.Fatalf("Platform Admin active delegation count = %d, want 2: %+v", len(platformDelegations), platformDelegations)
	}
	if _, err := repo.ListPlatformSchoolPermissionDelegations(ctx, actorPrincipalID, schoolID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("School Admin platform delegation listing error = %v, want ErrRolePermissionDenied", err)
	}

	if err := repo.GrantCustomRolePermission(
		ctx, actorPrincipalID, schoolID, customRole.ID, roleDelegation.ID, "students.read_basic",
	); err != nil {
		t.Fatalf("authorized custom-role permission grant failed: %v", err)
	}

	rolePermissions, err := repo.ListCustomRolePermissions(ctx, actorPrincipalID, schoolID, customRole.ID)
	if err != nil {
		t.Fatalf("authorized custom-role permission listing failed: %v", err)
	}
	if len(rolePermissions) != 1 || rolePermissions[0].PermissionKey != "students.read_basic" ||
		rolePermissions[0].DelegationID != roleDelegation.ID || !rolePermissions[0].DelegationActive ||
		!rolePermissions[0].PermissionActive {
		t.Fatalf("unexpected custom-role permission listing: %+v", rolePermissions)
	}

	// The School Admin's custom-role update authority is checked independently
	// from permissions.assign. Deactivating the catalogue permission inside
	// this rollback-scoped transaction simulates missing effective authority
	// without mutating the protected system-role permission bundle.
	if _, err := tx.Exec(ctx, `
		UPDATE permissions SET is_active = FALSE
		 WHERE permission_key = 'roles.update_custom'
	`); err != nil {
		t.Fatalf("temporarily deactivate roles.update_custom: %v", err)
	}
	if err := repo.RevokeCustomRolePermission(
		ctx, actorPrincipalID, schoolID, customRole.ID, "students.read_basic",
	); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("custom-role permission revoke without active roles.update_custom error = %v, want ErrRolePermissionDenied", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE permissions SET is_active = TRUE
		 WHERE permission_key = 'roles.update_custom'
	`); err != nil {
		t.Fatalf("restore roles.update_custom after revoke authorization test: %v", err)
	}
	if err := repo.GrantCustomRolePermission(
		ctx, actorPrincipalID, schoolID, customRole.ID, roleDelegation.ID, "students.read_basic",
	); !errors.Is(err, ErrRolePermissionAlreadyGranted) {
		t.Fatalf("duplicate custom-role permission error = %v, want ErrRolePermissionAlreadyGranted", err)
	}

	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, customRole.ID); err != nil {
		t.Fatalf("authorized staff role assignment failed: %v", err)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, customRole.ID); !errors.Is(err, ErrRoleAssignmentExists) {
		t.Fatalf("duplicate staff role assignment error = %v, want ErrRoleAssignmentExists", err)
	}
	assignments, err := repo.ListStaffRoleAssignments(ctx, actorPrincipalID, schoolID, targetPrincipalID)
	if err != nil {
		t.Fatalf("authorized staff role assignment listing failed: %v", err)
	}
	if len(assignments) != 1 || assignments[0].RoleID != customRole.ID {
		t.Fatalf("unexpected staff role assignments: %+v", assignments)
	}

	target := &models.AuthPrincipal{
		ID: targetPrincipalID, Type: "staff", Status: "active",
		TokenVersion: 1, SchoolID: schoolID,
	}
	assertPermission := func(permissionKey string, want bool) {
		t.Helper()
		resolved, resolveErr := loadEffectivePermissions(ctx, tx, target)
		if resolveErr != nil {
			t.Fatalf("resolve effective permissions: %v", resolveErr)
		}
		found := false
		for _, item := range resolved {
			if item == permissionKey {
				found = true
				break
			}
		}
		if found != want {
			t.Fatalf("effective permission %q present=%v, want %v; resolved=%v", permissionKey, found, want, resolved)
		}
	}
	assertPermission("students.read_basic", true)

	if err := repo.RevokeCustomRolePermission(ctx, actorPrincipalID, schoolID, customRole.ID, "students.read_basic"); err != nil {
		t.Fatalf("authorized custom-role permission revoke failed: %v", err)
	}
	assertPermission("students.read_basic", false)

	// Granting is subject to the same independent roles.update_custom gate.
	if _, err := tx.Exec(ctx, `
		UPDATE permissions SET is_active = FALSE
		 WHERE permission_key = 'roles.update_custom'
	`); err != nil {
		t.Fatalf("temporarily deactivate roles.update_custom before grant test: %v", err)
	}
	if err := repo.GrantCustomRolePermission(
		ctx, actorPrincipalID, schoolID, customRole.ID, roleDelegation.ID, "students.read_basic",
	); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("custom-role permission grant without active roles.update_custom error = %v, want ErrRolePermissionDenied", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE permissions SET is_active = TRUE
		 WHERE permission_key = 'roles.update_custom'
	`); err != nil {
		t.Fatalf("restore roles.update_custom after grant authorization test: %v", err)
	}
	if err := repo.GrantCustomRolePermission(
		ctx, actorPrincipalID, schoolID, customRole.ID, roleDelegation.ID, "students.read_basic",
	); err != nil {
		t.Fatalf("regrant custom-role permission with active delegation failed: %v", err)
	}
	assertPermission("students.read_basic", true)

	// Revoking the exact delegation must immediately disable an already
	// assigned custom-role permission, without waiting for role reassignment.
	if err := repo.RevokeSchoolPermissionDelegation(ctx, platformAdminPrincipalID, roleDelegation.ID); err != nil {
		t.Fatalf("revoke delegation backing an active custom-role grant: %v", err)
	}
	assertPermission("students.read_basic", false)

	staleRolePermissions, err := repo.ListCustomRolePermissions(ctx, actorPrincipalID, schoolID, customRole.ID)
	if err != nil {
		t.Fatalf("list custom-role permissions after delegation revocation: %v", err)
	}
	if len(staleRolePermissions) != 1 || staleRolePermissions[0].DelegationActive ||
		staleRolePermissions[0].DelegationID != roleDelegation.ID {
		t.Fatalf("revoked delegation grant should remain visible as stale: %+v", staleRolePermissions)
	}
	// Re-grant the same permission after revocation so the later forced audit
	// failure exercises an authorized role grant rather than a stale delegation.
	grantFailureDelegation, err := repo.GrantSchoolPermissionDelegation(
		ctx, platformAdminPrincipalID, schoolID, "attendance.read", true, false,
	)
	if err != nil { t.Fatalf("create active delegation for custom-role audit rollback: %v", err) }

	// Role revocation and permission override writes must roll back when
	// their append-only audit event cannot be inserted.
	auditFailureSuffix := fmt.Sprint(time.Now().UnixNano())
	auditFailureFunction := "test_role_audit_failure_" + auditFailureSuffix
	auditFailureTrigger := "trg_test_role_audit_failure_" + auditFailureSuffix
	if _, err := tx.Exec(ctx, fmt.Sprintf(
		"CREATE FUNCTION %s() RETURNS trigger LANGUAGE plpgsql AS $role_audit_failure$ BEGIN IF NEW.action IN ('school.role.created','platform.permission_delegation.granted','platform.permission_delegation.revoked','school.custom_role.permission_granted','school.custom_role.permission_revoked','school.staff.role_assigned','school.staff.role_revoked','school.staff.permission_override.set','school.staff.permission_override.removed') THEN RAISE EXCEPTION 'injected role audit failure'; END IF; RETURN NEW; END; $role_audit_failure$; CREATE TRIGGER %s BEFORE INSERT ON audit_events FOR EACH ROW EXECUTE FUNCTION %s();",
		auditFailureFunction, auditFailureTrigger, auditFailureFunction,
	)); err != nil {
		t.Fatalf("install role audit failure trigger: %v", err)
	}
	// Extend audit-failure atomicity checks across the remaining role-admin writes.
	failedRoleKey := "audit_failure_role_" + auditFailureSuffix
	if _, err := repo.CreateCustomRole(ctx, actorPrincipalID, schoolID, failedRoleKey, "Must Roll Back"); err == nil {
		t.Fatal("custom role creation succeeded despite forced audit failure")
	}
	var failedRoleCount int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM roles WHERE school_id=$1 AND role_key=$2", schoolID, failedRoleKey).Scan(&failedRoleCount); err != nil {
		t.Fatalf("count custom roles after audit failure: %v", err)
	}
	if failedRoleCount != 0 { t.Fatalf("custom roles after failed audited create=%d want=0", failedRoleCount) }

	if _, err := repo.GrantSchoolPermissionDelegation(ctx, platformAdminPrincipalID, schoolID, "students.read_basic", true, false); err == nil {
		t.Fatal("permission delegation grant succeeded despite forced audit failure")
	}
	var activeRoleDelegations int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM role_permission_delegations d JOIN permissions p ON p.id=d.permission_id WHERE d.school_id=$1 AND p.permission_key='students.read_basic' AND d.revoked_at IS NULL", schoolID).Scan(&activeRoleDelegations); err != nil {
		t.Fatalf("count delegations after failed grant: %v", err)
	}
	if activeRoleDelegations != 0 { t.Fatalf("active delegations after failed audited grant=%d want=0", activeRoleDelegations) }

	if err := repo.RevokeSchoolPermissionDelegation(ctx, platformAdminPrincipalID, overrideDelegation.ID); err == nil {
		t.Fatal("permission delegation revocation succeeded despite forced audit failure")
	}
	var delegationStillActive bool
	if err := tx.QueryRow(ctx, "SELECT revoked_at IS NULL FROM role_permission_delegations WHERE id=$1", overrideDelegation.ID).Scan(&delegationStillActive); err != nil {
		t.Fatalf("check delegation after failed revoke: %v", err)
	}
	if !delegationStillActive { t.Fatal("delegation was revoked despite audit failure") }

	if err := repo.RevokeCustomRolePermission(ctx, actorPrincipalID, schoolID, customRole.ID, "students.read_basic"); err == nil {
		t.Fatal("custom-role permission revocation succeeded despite forced audit failure")
	}
	var retainedRolePermissionCount int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE rp.role_id=$1 AND p.permission_key='students.read_basic'", customRole.ID).Scan(&retainedRolePermissionCount); err != nil {
		t.Fatalf("count custom-role grants after failed revoke: %v", err)
	}
	if retainedRolePermissionCount != 1 { t.Fatalf("custom-role grants after failed audited revoke=%d want=1", retainedRolePermissionCount) }

	var assignmentFailureTargetID int64
	if err := tx.QueryRow(ctx, "INSERT INTO users (school_id, username, password_hash, status) VALUES ($1,$2,$3,'active') RETURNING principal_id", schoolID, "ra-"+auditFailureSuffix, "integration-test-password-hash").Scan(&assignmentFailureTargetID); err != nil {
		t.Fatalf("create role-assignment audit-failure target: %v", err)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, assignmentFailureTargetID, customRole.ID); err == nil {
		t.Fatal("staff role assignment succeeded despite forced audit failure")
	}
	var failedAssignmentCount int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM principal_roles WHERE principal_id=$1 AND role_id=$2 AND revoked_at IS NULL", assignmentFailureTargetID, customRole.ID).Scan(&failedAssignmentCount); err != nil {
		t.Fatalf("count role assignments after failed audited create: %v", err)
	}
	if failedAssignmentCount != 0 { t.Fatalf("role assignments after failed audited create=%d want=0", failedAssignmentCount) }

	// A custom-role permission grant must roll back if its append-only audit event fails.
	// Use an active immutable role-delegation grant and an isolated custom role;
	// never mutate delegation provenance just to manufacture a test fixture.
	if err := repo.GrantCustomRolePermission(ctx, actorPrincipalID, schoolID, grantFailureRole.ID, grantFailureDelegation.ID, "attendance.read"); err == nil {
		t.Fatal("custom-role permission grant succeeded despite forced audit failure")
	}
	var failedRoleGrantCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM role_permissions rp JOIN permissions p ON p.id=rp.permission_id WHERE rp.role_id=$1 AND p.permission_key='attendance.read'`, grantFailureRole.ID).Scan(&failedRoleGrantCount); err != nil {
		t.Fatalf("count custom-role grants after failed audited grant: %v", err)
	}
	if failedRoleGrantCount != 0 { t.Fatalf("custom-role grants after failed audited grant=%d want=0", failedRoleGrantCount) }

	// Removing a user override is also atomic with its audit event.
	if tag, err := tx.Exec(ctx, `
		INSERT INTO user_permission_overrides (principal_id, school_id, permission_id, effect, reason, granted_by, delegation_id)
		SELECT $1, $2, p.id, 'deny', 'audit failure deletion fixture', $3, $4
		FROM permissions p WHERE p.permission_key='homework.create'
	`, targetPrincipalID, schoolID, actorPrincipalID, overrideDelegation.ID); err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("seed permission override deletion audit-failure fixture: rows=%d err=%v", tag.RowsAffected(), err)
	}
	if err := repo.DeleteStaffPermissionOverride(ctx, actorPrincipalID, schoolID, targetPrincipalID, "homework.create"); err == nil {
		t.Fatal("permission override deletion succeeded despite forced audit failure")
	}
	var retainedOverrideCount int
	if err := tx.QueryRow(ctx, `SELECT COUNT(*) FROM user_permission_overrides o JOIN permissions p ON p.id=o.permission_id WHERE o.principal_id=$1 AND o.school_id=$2 AND p.permission_key='homework.create'`, targetPrincipalID, schoolID).Scan(&retainedOverrideCount); err != nil {
		t.Fatalf("count permission overrides after failed audited deletion: %v", err)
	}
	if retainedOverrideCount != 1 { t.Fatalf("permission overrides after failed audited deletion=%d want=1", retainedOverrideCount) }
	if _, err := tx.Exec(ctx, `DELETE FROM user_permission_overrides WHERE principal_id=$1 AND school_id=$2 AND permission_id=(SELECT id FROM permissions WHERE permission_key='homework.create')`, targetPrincipalID, schoolID); err != nil {
		t.Fatalf("remove permission override audit-failure fixture: %v", err)
	}

	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, customRole.ID); err == nil {
		t.Fatal("role revocation succeeded despite forced audit failure")
	}
	var activeRoleAssignments int
	if err := tx.QueryRow(ctx, "SELECT COUNT(*) FROM principal_roles WHERE principal_id=$1 AND role_id=$2 AND revoked_at IS NULL", targetPrincipalID, customRole.ID).Scan(&activeRoleAssignments); err != nil {
		t.Fatalf("count role assignments after audit failure: %v", err)
	}
	if activeRoleAssignments != 1 {
		t.Fatalf("role assignment count after failed audited revocation=%d want=1", activeRoleAssignments)
	}
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, targetPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "audit rollback regression",
	); err == nil {
		t.Fatal("permission override succeeded despite forced audit failure")
	}
	var failedOverrideCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM user_permission_overrides
		WHERE principal_id=$1 AND school_id=$2 AND permission_id=(SELECT id FROM permissions WHERE permission_key='homework.create')
	`, targetPrincipalID, schoolID).Scan(&failedOverrideCount); err != nil {
		t.Fatalf("count permission overrides after audit failure: %v", err)
	}
	if failedOverrideCount != 0 {
		t.Fatalf("permission overrides after failed audited write=%d want=0", failedOverrideCount)
	}
	if _, err := tx.Exec(ctx, fmt.Sprintf("DROP TRIGGER %s ON audit_events; DROP FUNCTION %s();", auditFailureTrigger, auditFailureFunction)); err != nil {
		t.Fatalf("remove role audit failure trigger: %v", err)
	}
	if err := repo.RevokeSchoolPermissionDelegation(ctx, platformAdminPrincipalID, grantFailureDelegation.ID); err != nil {
		t.Fatalf("revoke active delegation used by audit-failure grant fixture: %v", err)
	}

	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, customRole.ID); err != nil {
		t.Fatalf("authorized staff role revocation failed: %v", err)
	}
	assertPermission("students.read_basic", false)
	assignments, err = repo.ListStaffRoleAssignments(ctx, actorPrincipalID, schoolID, targetPrincipalID)
	if err != nil {
		t.Fatalf("list staff role assignments after revoke: %v", err)
	}
	if len(assignments) != 0 {
		t.Fatalf("revoked staff role remains active: %+v", assignments)
	}
	// Role assignment and revocation audit records must be visible in the
	// target staff member's History & Activity timeline.
	history, err := NewUserRepository(tx).ListStaffAuditEvents(ctx, actorPrincipalID, schoolID, targetPrincipalID, StaffAuditEventFilter{Limit: 100})
	if err != nil {
		t.Fatalf("list staff history after role lifecycle: %v", err)
	}
	seenAssigned, seenRevoked := false, false
	for _, event := range history.Events {
		if event.ResourceType != "staff_principal" { continue }
		switch event.Action {
		case "school.staff.role_assigned": seenAssigned = true
		case "school.staff.role_revoked": seenRevoked = true
		}
	}
	if !seenAssigned || !seenRevoked {
		t.Fatalf("staff history missing role lifecycle events: assigned=%v revoked=%v events=%+v", seenAssigned, seenRevoked, history.Events)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, schoolAdminRoleID); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("reserved School Admin assignment error = %v, want ErrRoleNotFound", err)
	}

	// A peer School Admin is protected from role mutation, including the
	// addition or removal of otherwise assignable custom roles.
	var peerAdminPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active') RETURNING principal_id
	`, schoolID, "role-peer-"+suffix, "integration-test-password-hash").Scan(&peerAdminPrincipalID); err != nil {
		t.Fatalf("create peer School Admin fixture: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		VALUES ($1, $2, $3)
	`, peerAdminPrincipalID, schoolAdminRoleID, platformAdminPrincipalID); err != nil {
		t.Fatalf("assign protected peer School Admin role: %v", err)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, peerAdminPrincipalID, customRole.ID); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("assigning extra role to peer School Admin error = %v, want ErrRoleNotFound", err)
	}
	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, peerAdminPrincipalID, schoolAdminRoleID); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("revoking peer School Admin role error = %v, want ErrRoleNotFound", err)
	}
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, peerAdminPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "protected peer admin override test",
	); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("setting permission override for peer School Admin error = %v, want ErrDelegationNotFound", err)
	}

	// A pre-existing override on a protected peer admin must also be
	// immutable through the repository delete path.
	if tag, err := tx.Exec(ctx, `
		INSERT INTO user_permission_overrides
		    (principal_id, school_id, permission_id, effect, reason, granted_by, delegation_id)
		SELECT $1, $2, p.id, 'deny', 'protected peer admin existing override', $3, $4
		FROM permissions p WHERE p.permission_key = 'homework.create'
	`, peerAdminPrincipalID, schoolID, actorPrincipalID, overrideDelegation.ID); err != nil || tag.RowsAffected() != 1 {
		t.Fatalf("seed protected peer School Admin override: rows=%d err=%v", tag.RowsAffected(), err)
	}
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, peerAdminPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "attempt to replace protected peer admin override",
	); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("updating permission override for peer School Admin error = %v, want ErrDelegationNotFound", err)
	}
	if err := repo.DeleteStaffPermissionOverride(ctx, actorPrincipalID, schoolID, peerAdminPrincipalID, "homework.create"); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("deleting permission override for peer School Admin error = %v, want ErrDelegationNotFound", err)
	}
	var protectedOverrideCount int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*) FROM user_permission_overrides
		WHERE principal_id=$1 AND school_id=$2
		  AND permission_id=(SELECT id FROM permissions WHERE permission_key='homework.create')
	`, peerAdminPrincipalID, schoolID).Scan(&protectedOverrideCount); err != nil {
		t.Fatalf("count protected peer School Admin overrides after rejected delete: %v", err)
	}
	if protectedOverrideCount != 1 {
		t.Fatalf("protected peer School Admin override count after rejected delete=%d want=1", protectedOverrideCount)
	}
	var protectedOverrideEffect, protectedOverrideReason string
	if err := tx.QueryRow(ctx, `
		SELECT o.effect, o.reason FROM user_permission_overrides o
		JOIN permissions p ON p.id = o.permission_id
		WHERE o.principal_id=$1 AND o.school_id=$2 AND p.permission_key='homework.create'
	`, peerAdminPrincipalID, schoolID).Scan(&protectedOverrideEffect, &protectedOverrideReason); err != nil {
		t.Fatalf("read protected peer override after rejected update/delete: %v", err)
	}
	if protectedOverrideEffect != "deny" || protectedOverrideReason != "protected peer admin existing override" {
		t.Fatalf("protected peer override changed after rejected update/delete: effect=%q reason=%q", protectedOverrideEffect, protectedOverrideReason)
	}

	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, targetPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "integration test allow",
	); err != nil {
		t.Fatalf("authorized ALLOW override failed: %v", err)
	}
	assertPermission("homework.create", true)
	overrides, err := repo.ListStaffPermissionOverrides(ctx, actorPrincipalID, schoolID, targetPrincipalID)
	if err != nil {
		t.Fatalf("authorized staff override listing failed: %v", err)
	}
	if len(overrides) != 1 || overrides[0].Effect != "allow" || overrides[0].DelegationID != overrideDelegation.ID {
		t.Fatalf("unexpected ALLOW override listing: %+v", overrides)
	}

	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, targetPrincipalID, overrideDelegation.ID,
		"homework.create", "deny", "integration test explicit deny",
	); err != nil {
		t.Fatalf("authorized DENY override update failed: %v", err)
	}
	assertPermission("homework.create", false)
	overrides, err = repo.ListStaffPermissionOverrides(ctx, actorPrincipalID, schoolID, targetPrincipalID)
	if err != nil {
		t.Fatalf("list staff overrides after DENY update: %v", err)
	}
	if len(overrides) != 1 || overrides[0].Effect != "deny" {
		t.Fatalf("DENY override did not replace ALLOW: %+v", overrides)
	}
	if err := repo.DeleteStaffPermissionOverride(ctx, actorPrincipalID, schoolID, targetPrincipalID, "homework.create"); err != nil {
		t.Fatalf("authorized staff override deletion failed: %v", err)
	}
	assertPermission("homework.create", false)
	overrides, err = repo.ListStaffPermissionOverrides(ctx, actorPrincipalID, schoolID, targetPrincipalID)
	if err != nil {
		t.Fatalf("list staff overrides after deletion: %v", err)
	}
	if len(overrides) != 0 {
		t.Fatalf("deleted staff override remains: %+v", overrides)
	}

	// An ALLOW override must also stop working immediately when the exact
	// user-override delegation is revoked.
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, targetPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "verify live override delegation revocation",
	); err != nil {
		t.Fatalf("recreate ALLOW override before delegation revocation: %v", err)
	}
	assertPermission("homework.create", true)
	if err := repo.RevokeSchoolPermissionDelegation(ctx, platformAdminPrincipalID, overrideDelegation.ID); err != nil {
		t.Fatalf("revoke delegation backing an active ALLOW override: %v", err)
	}
	assertPermission("homework.create", false)

	// A School Admin from School A must not read or mutate School B's role
	// administration state, even when supplied with School B identifiers.
	var otherSchoolID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO schools (name, code, status)
		VALUES ($1, $2, 'active')
		RETURNING id
	`, "RBAC Isolation School "+suffix, "RBAC-ISO-"+suffix).Scan(&otherSchoolID); err != nil {
		t.Fatalf("create second-school isolation fixture: %v", err)
	}
	var otherSchoolPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active')
		RETURNING principal_id
	`, otherSchoolID, "oth-"+suffix, "integration-test-password-hash").Scan(&otherSchoolPrincipalID); err != nil {
		t.Fatalf("create second-school staff fixture: %v", err)
	}
	if _, err := repo.ListSchoolRoles(ctx, actorPrincipalID, otherSchoolID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("School A actor listing School B roles error = %v, want ErrRolePermissionDenied", err)
	}
	if _, err := repo.CreateCustomRole(ctx, actorPrincipalID, otherSchoolID, "cross_school_"+suffix, "Cross School Role"); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("School A actor creating School B role error = %v, want ErrRolePermissionDenied", err)
	}
	crossSchoolAssignments, err := repo.ListStaffRoleAssignments(ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID)
	if err != nil {
		t.Fatalf("list role assignments for foreign-school target: %v", err)
	}
	if len(crossSchoolAssignments) != 0 {
		t.Fatalf("School A actor received School B role assignments: %+v", crossSchoolAssignments)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID, customRole.ID); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("School A actor assigning role to School B staff error = %v, want ErrRoleNotFound", err)
	}
	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID, customRole.ID); !errors.Is(err, ErrRoleNotFound) {
		t.Fatalf("School A actor revoking School B staff role error = %v, want ErrRoleNotFound", err)
	}
	if err := repo.SetStaffPermissionOverride(
		ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID, overrideDelegation.ID,
		"homework.create", "allow", "cross-school isolation test",
	); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("School A actor overriding School B staff error = %v, want ErrDelegationNotFound", err)
	}
	crossSchoolOverrides, err := repo.ListStaffPermissionOverrides(ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID)
	if err != nil {
		t.Fatalf("list permission overrides for foreign-school target: %v", err)
	}
	if len(crossSchoolOverrides) != 0 {
		t.Fatalf("School A actor received School B permission overrides: %+v", crossSchoolOverrides)
	}
	if err := repo.DeleteStaffPermissionOverride(ctx, actorPrincipalID, schoolID, otherSchoolPrincipalID, "homework.create"); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("School A actor deleting School B staff override error = %v, want ErrDelegationNotFound", err)
	}

	if err := repo.RevokeSchoolPermissionDelegation(ctx, platformAdminPrincipalID, overrideDelegation.ID); !errors.Is(err, ErrDelegationNotFound) {
		t.Fatalf("duplicate delegation revoke error = %v, want ErrDelegationNotFound", err)
	}
	delegations, err = repo.ListSchoolPermissionDelegations(ctx, actorPrincipalID, schoolID)
	if err != nil {
		t.Fatalf("list delegations after revocation: %v", err)
	}
	if len(delegations) != 0 {
		t.Fatalf("revoked delegations remain active: %+v", delegations)
	}

	if _, err := repo.GrantSchoolPermissionDelegation(
		ctx, actorPrincipalID, schoolID, "students.read_basic", true, false,
	); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("School Admin delegation grant error = %v, want ErrRolePermissionDenied", err)
	}
	if _, err := repo.ListSchoolPermissionDelegations(ctx, targetPrincipalID, schoolID); !errors.Is(err, ErrRolePermissionDenied) {
		t.Fatalf("non-admin delegation listing error = %v, want ErrRolePermissionDenied", err)
	}

	var schoolAdminAuditCount, platformAdminAuditCount int
	if err := tx.QueryRow(ctx, `
		SELECT
		    COUNT(*) FILTER (WHERE actor_principal_id = $1),
		    COUNT(*) FILTER (WHERE actor_principal_id = $2)
		  FROM audit_events
		 WHERE actor_principal_id IN ($1, $2)
		   AND school_id = $3
		   AND resource_id IN ($4, $5, $6, $7)
		   AND action IN (
		       'school.role.created',
		       'platform.permission_delegation.granted',
		       'platform.permission_delegation.revoked',
		       'school.custom_role.permission_granted',
		       'school.custom_role.permission_revoked',
		       'school.staff.permission_override.set',
		       'school.staff.permission_override.removed',
		       'school.staff.role_assigned',
		       'school.staff.role_revoked'
		   )
	`, actorPrincipalID, platformAdminPrincipalID, schoolID, fmt.Sprint(customRole.ID),
		fmt.Sprint(roleDelegation.ID), fmt.Sprint(overrideDelegation.ID),
		fmt.Sprint(targetPrincipalID)).Scan(&schoolAdminAuditCount, &platformAdminAuditCount); err != nil {
		t.Fatalf("count role administration audit events: %v", err)
	}
	if schoolAdminAuditCount != 10 || platformAdminAuditCount != 4 {
		t.Fatalf("role administration audit counts = School Admin %d, Platform Admin %d; want 10 and 4",
			schoolAdminAuditCount, platformAdminAuditCount)
	}
}


func TestTeacherRoleAssignmentRequiresActiveTeachingProfilePostgresIntegration(t *testing.T) {
	_, pool, actorUserID := newPostgresIntegrationRepository(t)
	platformAdminPrincipalID := ensurePlatformAdminLifecycleActor(t, pool)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	calendarCtx, calendarErr := integrationSchoolCalendarContext(ctx, pool, actorUserID)
	if calendarErr != nil { t.Fatalf("attach school calendar: %v", calendarErr) }
	ctx = calendarCtx

	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin Teacher role eligibility integration transaction: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var schoolID, actorPrincipalID, schoolAdminRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT school_id,principal_id FROM users WHERE id=$1
	`, actorUserID).Scan(&schoolID, &actorPrincipalID); err != nil {
		t.Fatalf("load School Admin actor fixture: %v", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT id FROM roles WHERE school_id=$1 AND principal_type='staff'
		  AND scope_type='school' AND role_key='school_admin' AND is_system=TRUE
	`, schoolID).Scan(&schoolAdminRoleID); err != nil {
		t.Fatalf("load School Admin system role: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO principal_roles(principal_id,role_id,assigned_by)
		VALUES($1,$2,$3)
	`, actorPrincipalID, schoolAdminRoleID, platformAdminPrincipalID); err != nil {
		t.Fatalf("grant School Admin role to Teacher eligibility actor: %v", err)
	}

	suffix := fmt.Sprintf("%d", time.Now().UnixNano())
	var targetPrincipalID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO users (school_id,username,password_hash,status)
		VALUES ($1,$2,$3,'active')
		RETURNING principal_id
	`, schoolID, "tguard-"+suffix, "integration-test-password-hash").Scan(&targetPrincipalID); err != nil {
		t.Fatalf("create Teacher role eligibility target: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO staff_profiles
			(principal_id,school_id,employee_code,full_name,designation,mobile_number,employment_status,staff_type)
		VALUES ($1,$2,$3,'Role Guard Target','Support Staff','9876543210','active','non_teaching')
	`, targetPrincipalID, schoolID, "TG-"+suffix); err != nil {
		t.Fatalf("create Non-teaching target profile: %v", err)
	}

	var teacherRoleID int64
	if err := tx.QueryRow(ctx, `
		SELECT id FROM roles
		WHERE school_id=$1 AND principal_type='staff' AND scope_type='school'
		  AND role_key='teacher' AND is_system=TRUE
	`, schoolID).Scan(&teacherRoleID); err != nil {
		t.Fatalf("load school Teacher system role: %v", err)
	}

	repo := NewRoleRepository(tx)
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, teacherRoleID); !errors.Is(err, ErrTeacherRoleRequiresTeachingStaff) {
		t.Fatalf("Teacher role assignment to Non-teaching employee error = %v, want ErrTeacherRoleRequiresTeachingStaff", err)
	}

	if _, err := tx.Exec(ctx, `
		UPDATE staff_profiles SET staff_type='teaching' WHERE principal_id=$1 AND school_id=$2
	`, targetPrincipalID, schoolID); err != nil {
		t.Fatalf("classify target as Teaching: %v", err)
	}
	if err := repo.AssignStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, teacherRoleID); err != nil {
		t.Fatalf("assign Teacher role to active Teaching employee: %v", err)
	}

	target := &models.AuthPrincipal{
		ID: targetPrincipalID, Type: "staff", Status: "active",
		TokenVersion: 1, SchoolID: schoolID,
	}
	resolved, err := loadEffectivePermissions(ctx, tx, target)
	if err != nil {
		t.Fatalf("resolve active Teaching employee permissions: %v", err)
	}
	if !slices.Contains(resolved, "students.read_basic") || !slices.Contains(resolved, "timetable.read") {
		t.Fatalf("active Teaching employee did not receive Teacher role permissions: %v", resolved)
	}

	// Simulate a legacy inconsistent row to prove the runtime resolver also
	// suppresses Teacher permissions if a non-Teaching profile is encountered.
	if _, err := tx.Exec(ctx, "ALTER TABLE public.staff_profiles DISABLE TRIGGER trg_v73_guard_teacher_profile_type_transition"); err != nil {
		t.Fatalf("temporarily disable Teacher profile transition guard: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE staff_profiles SET staff_type='non_teaching' WHERE principal_id=$1 AND school_id=$2
	`, targetPrincipalID, schoolID); err != nil {
		t.Fatalf("simulate legacy Non-teaching profile with Teacher role: %v", err)
	}
	if _, err := tx.Exec(ctx, "ALTER TABLE public.staff_profiles ENABLE TRIGGER trg_v73_guard_teacher_profile_type_transition"); err != nil {
		t.Fatalf("restore Teacher profile transition guard: %v", err)
	}
	resolved, err = loadEffectivePermissions(ctx, tx, target)
	if err != nil {
		t.Fatalf("resolve legacy Non-teaching employee permissions: %v", err)
	}
	if slices.Contains(resolved, "students.read_basic") || slices.Contains(resolved, "timetable.read") {
		t.Fatalf("legacy Non-teaching employee retained Teacher role permissions: %v", resolved)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE staff_profiles SET staff_type='teaching' WHERE principal_id=$1 AND school_id=$2
	`, targetPrincipalID, schoolID); err != nil {
		t.Fatalf("restore Teaching profile after legacy resolver check: %v", err)
	}

	if _, err := tx.Exec(ctx, "SAVEPOINT teacher_role_profile_transition"); err != nil {
		t.Fatalf("create Teacher profile transition savepoint: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE staff_profiles SET staff_type='non_teaching' WHERE principal_id=$1 AND school_id=$2
	`, targetPrincipalID, schoolID); err == nil {
		t.Fatal("database allowed a Teaching employee with an active Teacher role to become Non-teaching")
	}
	if _, err := tx.Exec(ctx, "ROLLBACK TO SAVEPOINT teacher_role_profile_transition"); err != nil {
		t.Fatalf("rollback rejected Teacher profile transition: %v", err)
	}
	if _, err := tx.Exec(ctx, "RELEASE SAVEPOINT teacher_role_profile_transition"); err != nil {
		t.Fatalf("release Teacher profile transition savepoint: %v", err)
	}

	profileUpdate := models.StaffProfile{
		StaffType: "non_teaching", EmployeeCode: "TG-" + suffix,
		FullName: "Role Guard Target", Designation: "Support Staff",
		MobileNumber: "9876543210", EmploymentStatus: "active",
	}
	if _, err := NewUserRepository(tx).UpdateStaffProfile(ctx, actorPrincipalID, schoolID, targetPrincipalID, profileUpdate); !errors.Is(err, ErrStaffTeacherRoleMustBeRevoked) {
		t.Fatalf("staff profile update with active Teacher role error = %v, want ErrStaffTeacherRoleMustBeRevoked", err)
	}

	if err := repo.RevokeStaffRole(ctx, actorPrincipalID, schoolID, targetPrincipalID, teacherRoleID); err != nil {
		t.Fatalf("revoke Teacher role before changing staff type: %v", err)
	}
	if _, err := NewUserRepository(tx).UpdateStaffProfile(ctx, actorPrincipalID, schoolID, targetPrincipalID, profileUpdate); err != nil {
		t.Fatalf("change staff type through profile repository after Teacher role revocation: %v", err)
	}
}
