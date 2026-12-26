package repository

import (
	"context"
	"errors"
	"fmt"

	"school-management-system/internal/models"

	"github.com/jackc/pgx/v5"
)

// PrincipalAuthorizationRepository loads live principal identity and a
// conservative effective-permission set for each protected request.
type principalAuthorizationDB interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

type PrincipalAuthorizationRepository struct {
	db principalAuthorizationDB
}

func NewPrincipalAuthorizationRepository(db principalAuthorizationDB) *PrincipalAuthorizationRepository {
	return &PrincipalAuthorizationRepository{db: db}
}

func (r *PrincipalAuthorizationRepository) LoadPrincipalForAuthentication(
	ctx context.Context,
	principalID int64,
) (*models.AuthPrincipal, error) {
	if principalID <= 0 {
		return nil, models.ErrPrincipalNotAuthenticated
	}

	const query = `
SELECT ap.id, ap.principal_type, ap.status, ap.token_version,
       COALESCE(u.school_id, 0), COALESCE(u.username, ''),
       COALESCE(u.must_change_password, FALSE),
       COALESCE(u.status, ''), COALESCE(s.status, ''),
       (pa.principal_id IS NOT NULL),
       (parent.mobile_verified_at IS NOT NULL),
       EXISTS (
         SELECT 1
         FROM parent_guardian_links pgl
         JOIN guardians g ON g.id = pgl.guardian_id AND g.school_id = pgl.school_id
          JOIN schools linked_school ON linked_school.id = pgl.school_id AND linked_school.status = 'active'
          JOIN student_guardians sg ON sg.guardian_id = g.id AND sg.school_id = g.school_id
         JOIN students st ON st.id = sg.student_id AND st.school_id = sg.school_id
         WHERE pgl.principal_id = ap.id
           AND pgl.revoked_at IS NULL
           AND sg.revoked_at IS NULL
           AND g.status = 'active'
           AND st.status = 'active'
           AND g.parent_portal_enabled_at IS NOT NULL
       ),
       CASE
         WHEN ap.principal_type='platform_admin' OR
              (ap.principal_type='staff' AND EXISTS (
                SELECT 1 FROM principal_roles mpr JOIN roles mr ON mr.id=mpr.role_id
                WHERE mpr.principal_id=ap.id AND mpr.revoked_at IS NULL
                  AND mr.is_system=TRUE AND mr.role_key='school_admin'
                  AND mr.principal_type='staff' AND mr.scope_type='school'
                  AND mr.school_id=u.school_id
              ))
         THEN EXISTS (SELECT 1 FROM principal_mfa_credentials mc
                      WHERE mc.principal_id=ap.id AND mc.method='totp' AND mc.verified_at IS NOT NULL)
         ELSE TRUE
       END,
       (ap.principal_type='platform_admin' OR
        (ap.principal_type='staff' AND EXISTS (
          SELECT 1 FROM principal_roles apr JOIN roles ar ON ar.id=apr.role_id
          WHERE apr.principal_id=ap.id AND apr.revoked_at IS NULL
            AND ar.is_system=TRUE AND ar.role_key='school_admin'
            AND ar.principal_type='staff' AND ar.scope_type='school'
            AND ar.school_id=u.school_id
        ))),
       (u.principal_id IS NOT NULL)::int +
       (pa.principal_id IS NOT NULL)::int +
       (parent.principal_id IS NOT NULL)::int,
       s.timezone
FROM auth_principals ap
LEFT JOIN users u ON u.principal_id = ap.id
LEFT JOIN schools s ON s.id = u.school_id
LEFT JOIN platform_admin_accounts pa ON pa.principal_id = ap.id
LEFT JOIN parent_accounts parent ON parent.principal_id = ap.id
WHERE ap.id = $1`

	var p models.AuthPrincipal
	var staffStatus, schoolStatus string
	var mustChangePassword bool
	var hasPlatformAccount, mobileVerified, hasEligibleParentLink, mfaVerified, requiresAdminSessionActivity bool
	var subtypeCount int
	var schoolTimezone *string
	err := r.db.QueryRow(ctx, query, principalID).Scan(
		&p.ID, &p.Type, &p.Status, &p.TokenVersion,
		&p.SchoolID, &p.Username, &mustChangePassword, &staffStatus, &schoolStatus,
		&hasPlatformAccount, &mobileVerified, &hasEligibleParentLink, &mfaVerified, &requiresAdminSessionActivity, &subtypeCount, &schoolTimezone,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, models.ErrPrincipalNotAuthenticated
	}
	if err != nil {
		return nil, fmt.Errorf("load principal for authentication: %w", err)
	}

	if p.Status != "active" || p.TokenVersion <= 0 || subtypeCount != 1 || !mfaVerified {
		return nil, models.ErrPrincipalNotAuthenticated
	}
	switch p.Type {
	case "staff":
		if p.SchoolID <= 0 || p.Username == "" || staffStatus != "active" || schoolStatus != "active" {
			return nil, models.ErrPrincipalNotAuthenticated
		}
	case "platform_admin":
		if !hasPlatformAccount {
			return nil, models.ErrPrincipalNotAuthenticated
		}
	case "parent":
		if !mobileVerified || !hasEligibleParentLink {
			return nil, models.ErrPrincipalNotAuthenticated
		}
	default:
		return nil, models.ErrPrincipalNotAuthenticated
	}
	p.MobileVerified = mobileVerified
	if p.Type == "staff" { p.SchoolTimezone = schoolTimezone }
	p.MustChangePassword = p.Type == "staff" && mustChangePassword
	p.RequiresAdminSessionActivity = requiresAdminSessionActivity
	return &p, nil
}

// LoadEffectivePermissions resolves system-role grants, custom-role grants
// bound to their exact active delegation, and user-specific overrides. A
// revoked delegation cannot revive a grant after a later delegation is issued
// for the same school/permission pair.
type authorizationQueryer interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func (r *PrincipalAuthorizationRepository) LoadEffectivePermissions(
	ctx context.Context,
	principal *models.AuthPrincipal,
) ([]string, error) {
	return loadEffectivePermissions(ctx, r.db, principal)
}

func loadEffectivePermissions(
	ctx context.Context,
	db authorizationQueryer,
	principal *models.AuthPrincipal,
) ([]string, error) {
	if db == nil || principal == nil || principal.ID <= 0 {
		return nil, fmt.Errorf("invalid principal")
	}

	const roleQuery = `
SELECT DISTINCT r.role_key, p.permission_key
FROM principal_roles pr
JOIN roles r ON r.id = pr.role_id
JOIN role_permissions rp ON rp.role_id = r.id
JOIN permissions p ON p.id = rp.permission_id
LEFT JOIN role_permission_delegations d
  ON d.id = rp.delegation_id
 AND d.school_id = r.school_id
 AND d.permission_id = rp.permission_id
 AND d.can_assign_to_roles = TRUE
 AND d.revoked_at IS NULL
WHERE pr.principal_id = $1
  AND pr.revoked_at IS NULL
  AND p.is_active = TRUE
  AND (
      r.role_key <> 'teacher'
      OR EXISTS (
          SELECT 1
          FROM staff_profiles teacher_profile
          WHERE teacher_profile.principal_id = pr.principal_id
            AND teacher_profile.school_id = r.school_id
            AND teacher_profile.staff_type = 'teaching'
            AND teacher_profile.employment_status = 'active'
      )
  )
  AND (
      (r.is_system = TRUE AND rp.delegation_id IS NULL)
      OR
      (r.is_system = FALSE AND r.scope_type = 'school' AND d.id IS NOT NULL)
  )
  AND r.principal_type = $2
  AND (
      ($2 = 'staff' AND r.scope_type = 'school' AND r.school_id = $3)
      OR ($2 = 'platform_admin' AND r.scope_type = 'platform' AND r.school_id IS NULL)
      OR ($2 = 'parent' AND r.scope_type = 'global' AND r.school_id IS NULL)
  )`

	rows, err := db.Query(ctx, roleQuery, principal.ID, principal.Type, nullableSchoolID(principal))
	if err != nil {
		return nil, fmt.Errorf("load effective role permissions: %w", err)
	}
	set := make(map[string]struct{})
	for rows.Next() {
		var roleKey, key string
		if err := rows.Scan(&roleKey, &key); err != nil {
			rows.Close()
			return nil, fmt.Errorf("scan role permission: %w", err)
		}
        // Leave types are a centrally maintained system catalogue. Ignore any
        // stale role grant so schools cannot mutate the catalogue through old assignments.
        if key == "staff.leave.manage_types" {
            continue
        }
		// Enforce the approved School Admin permission bundle at runtime as a
		// second barrier, including protection from future permission catalogue rows.
		if principal.Type == "staff" && roleKey == "school_admin" && !approvedSchoolAdminPermissions[key] {
			continue
		}
		set[key] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, fmt.Errorf("iterate role permissions: %w", err)
	}
	rows.Close()

	if principal.Type == "staff" {
		// ALLOW overrides are effective only while the exact delegation row
		// that authorized them remains active. A later delegation for the same
		// permission has a different ID and cannot revive this override.
		const allowQuery = `
SELECT p.permission_key
FROM user_permission_overrides o
JOIN permissions p ON p.id = o.permission_id
JOIN role_permission_delegations d
  ON d.id = o.delegation_id
 AND d.school_id = o.school_id
 AND d.permission_id = o.permission_id
 AND d.can_override_users = TRUE
 AND d.revoked_at IS NULL
WHERE o.principal_id = $1 AND o.school_id = $2
  AND o.effect = 'allow' AND p.is_active = TRUE`
		rows, err := db.Query(ctx, allowQuery, principal.ID, principal.SchoolID)
		if err != nil {
			return nil, fmt.Errorf("load delegated permission allowances: %w", err)
		}
		for rows.Next() {
			var key string
            if err := rows.Scan(&key); err != nil {
                rows.Close()
                return nil, fmt.Errorf("scan delegated permission allowance: %w", err)
            }
            if key == "staff.leave.manage_types" {
                continue
            }
            set[key] = struct{}{}
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("iterate delegated permission allowances: %w", err)
		}
		rows.Close()

		const denyQuery = `
SELECT p.permission_key
FROM user_permission_overrides o
JOIN permissions p ON p.id = o.permission_id
WHERE o.principal_id = $1 AND o.school_id = $2
  AND o.effect = 'deny' AND p.is_active = TRUE`
		rows, err = db.Query(ctx, denyQuery, principal.ID, principal.SchoolID)
		if err != nil {
			return nil, fmt.Errorf("load explicit permission denials: %w", err)
		}
		for rows.Next() {
			var key string
			if err := rows.Scan(&key); err != nil {
				rows.Close()
				return nil, fmt.Errorf("scan permission denial: %w", err)
			}
			delete(set, key)
		}
		if err := rows.Err(); err != nil {
			rows.Close()
			return nil, fmt.Errorf("iterate permission denials: %w", err)
		}
		rows.Close()
	}

	result := make([]string, 0, len(set))
	for key := range set {
		result = append(result, key)
	}
	return result, nil
}

func nullableSchoolID(principal *models.AuthPrincipal) any {
	if principal.SchoolID <= 0 {
		return nil
	}
	return principal.SchoolID
}

var approvedSchoolAdminPermissions = map[string]bool{
	"school.settings.read":              true,
	"school.settings.update":            true,
	"school.audit.read":                 true,
	"academic_years.read":               true,
	"academic_years.manage":             true,
	"classes.read":                      true,
	"classes.manage":                    true,
	"subjects.read":                     true,
	"subjects.manage":                   true,
	"teacher_assignments.read":          true,
	"teacher_assignments.manage":        true,
	"class_incharge_assignments.read":   true,
	"class_incharge_assignments.manage": true,
	"students.read_basic":               true,
	"students.read_sensitive":           true,
	"students.create":                   true,
	"students.update":                   true,
	"students.archive":                  true,
	"guardians.read":                    true,
	"guardians.manage":                  true,
	"attendance.read":                   true,
	"attendance.mark":                   true,
	"attendance.update_same_day":        true,
	"attendance.correct_past":           true,
	"staff.attendance.read":              true,
	"staff.attendance.mark":              true,
	"staff.attendance.update_same_day":   true,
	"staff.attendance.correct_past":      true,
	"staff.leave.read":                   true,
	"staff.leave.manage_requests":        true,
	"staff.leave.decide":                 true,
	"staff.holidays.read":                true,
	"staff.holidays.manage":              true,
	"staff.substitutions.read":            true,
	"staff.substitutions.manage":          true,
	"staff.credentials.verify":            true,
	"timetable.read":                    true,
	"timetable.manage":                  true,
	"homework.read":                     true,
	"homework.create":                   true,
	"homework.update":                   true,
	"homework.delete":                   true,
	"exams.read":                        true,
	"exams.manage":                      true,
	"results.read":                      true,
	"results.enter":                     true,
	"results.update":                    true,
	"results.publish":                   true,
	"notices.read":                      true,
	"notices.create":                    true,
	"notices.update":                    true,
	"notices.publish":                   true,
	"notices.delete":                    true,
	"users.read":                        true,
	"users.create":                      true,
	"users.update":                      true,
	"users.disable":                     true,
	"users.password_reset":              true,
	"roles.read":                        true,
	"roles.create_custom":               true,
	"roles.update_custom":               true,
	"roles.assign":                      true,
	"permissions.read":                  true,
	"permissions.assign":                true,
	"permissions.override":              true,
}


// CheckAndTouchAdminSession retains its historical interface name. It now
// validates only the active refresh-session family; no idle activity timeout
// is applied to administrators or other principals.
func (r *PrincipalAuthorizationRepository) CheckAndTouchAdminSession(ctx context.Context, principalID int64, familyID string) (bool, bool, error) {
	if principalID <= 0 || familyID == "" {
		return false, false, nil
	}
	const query = `
WITH principal_state AS (
    SELECT ap.id, COALESCE(u.school_id,0) AS school_id,
           (ap.principal_type='platform_admin' OR
            (ap.principal_type='staff' AND EXISTS (
                SELECT 1 FROM principal_roles pr
                JOIN roles ro ON ro.id=pr.role_id
                WHERE pr.principal_id=ap.id AND pr.revoked_at IS NULL
                  AND ro.is_system=TRUE AND ro.role_key='school_admin'
                  AND ro.principal_type='staff' AND ro.scope_type='school'
                  AND ro.school_id=u.school_id
            ))) AS is_admin
    FROM auth_principals ap
    LEFT JOIN users u ON u.principal_id=ap.id
    WHERE ap.id=$1
),
family_lock AS MATERIALIZED (
    SELECT pg_advisory_xact_lock(hashtextextended($2,0))
    FROM principal_state
),
valid_family AS (
    SELECT EXISTS (
        SELECT 1
        FROM refresh_sessions rs
        CROSS JOIN family_lock
        WHERE rs.family_id::text=$2
          AND rs.principal_id=$1
          AND rs.revoked_at IS NULL
          AND rs.expires_at>NOW()
    ) AS is_valid
)
SELECT COALESCE((SELECT is_admin FROM principal_state),FALSE),
       COALESCE((SELECT is_valid FROM valid_family),FALSE)
`
	var isAdmin, valid bool
	if err := r.db.QueryRow(ctx, query, principalID, familyID).Scan(&isAdmin, &valid); err != nil {
		return false, false, fmt.Errorf("validate refresh-session family: %w", err)
	}
	return isAdmin, valid, nil
}
