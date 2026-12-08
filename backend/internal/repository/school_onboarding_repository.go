package repository

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"time"

    "school-management-system/internal/schooltime"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrSchoolCodeTaken = errors.New("school code already exists")
	ErrPlatformSchoolListDenied = errors.New("platform school listing is not authorized")
	ErrInvalidSchoolTimezone = errors.New("school timezone is not recognized by PostgreSQL")
)

type PlatformSchoolRecord struct {
	ID int64 `json:"id"`
	Timezone *string `json:"timezone"`
	TimezoneConfigured bool `json:"timezone_configured"`
	TimezoneValid bool `json:"timezone_valid"`
	Name string `json:"name"`
	Code string `json:"code"`
	Status string `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type SchoolOnboardingResult struct {
	Timezone string
	SchoolID         int64
	SchoolName       string
	SchoolCode       string
	SchoolStatus     string
	AdminPrincipalID int64
	AdminUsername    string
}

type SchoolOnboardingRepository struct {
	db *pgxpool.Pool
}

func NewSchoolOnboardingRepository(db *pgxpool.Pool) *SchoolOnboardingRepository {
	return &SchoolOnboardingRepository{db: db}
}

// ValidateSchoolTimezone requires the exact identifier to exist in PostgreSQL.
func (r *SchoolOnboardingRepository) ValidateSchoolTimezone(ctx context.Context, timezone string) error {
	if r == nil || r.db == nil { return ErrInvalidUser }
	var exists bool
	if err := r.db.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM pg_timezone_names WHERE name=$1)", timezone).Scan(&exists); err != nil { return fmt.Errorf("validate school timezone in PostgreSQL: %w", err) }
	if !exists { return ErrInvalidSchoolTimezone }
	return nil
}

// CreateSchoolWithAdmin commits the school, V13 role provisioning, first
// School Admin identity, role assignment and audit event as one transaction.
func (r *SchoolOnboardingRepository) CreateSchoolWithAdmin(
	ctx context.Context,
	actorPrincipalID int64,
	name, code, timezone, adminUsername, passwordHash string,
) (*SchoolOnboardingResult, error) {
	if r == nil || r.db == nil || actorPrincipalID <= 0 ||
		name == "" || code == "" || timezone == "" || adminUsername == "" || passwordHash == "" {
		return nil, ErrInvalidUser
	}

	tx, err := r.db.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin school onboarding transaction: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	result := &SchoolOnboardingResult{}
	err = tx.QueryRow(ctx, `
		INSERT INTO schools (name, code, status, timezone)
		VALUES ($1, $2, 'active', $3)
		RETURNING id, name, code, status, timezone
	`, name, code, timezone).Scan(&result.SchoolID, &result.SchoolName, &result.SchoolCode, &result.SchoolStatus, &result.Timezone)
	if err != nil {
		return nil, mapSchoolOnboardingError(err)
	}

	// V4's BEFORE INSERT trigger creates the canonical active staff principal.
	err = tx.QueryRow(ctx, `
		INSERT INTO users (school_id, username, password_hash, status)
		VALUES ($1, $2, $3, 'active')
		RETURNING principal_id, username
	`, result.SchoolID, adminUsername, passwordHash).Scan(&result.AdminPrincipalID, &result.AdminUsername)
	if err != nil {
		return nil, mapSchoolOnboardingError(err)
	}

	// The database trigger independently verifies the assigning Platform
	// Admin has platform.school_admins.create.
	var assignmentID int64
	err = tx.QueryRow(ctx, `
		INSERT INTO principal_roles (principal_id, role_id, assigned_by)
		SELECT $1, r.id, $2
		  FROM roles r
		 WHERE r.school_id = $3
		   AND r.principal_type = 'staff'
		   AND r.scope_type = 'school'
		   AND r.role_key = 'school_admin'
		   AND r.is_system = TRUE
		RETURNING id
	`, result.AdminPrincipalID, actorPrincipalID, result.SchoolID).Scan(&assignmentID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, fmt.Errorf("provisioned School Admin system role is missing")
		}
		return nil, mapSchoolOnboardingError(err)
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO audit_events
			(actor_principal_id, school_id, action, resource_type, resource_id, outcome, metadata)
		VALUES ($1, $2, 'platform.school.created', 'school', $3, 'success',
		        jsonb_build_object('school_code', $4::text, 'school_admin_principal_id', $5::bigint, 'timezone', $6::text))
	`, actorPrincipalID, result.SchoolID, strconv.FormatInt(result.SchoolID, 10), result.SchoolCode, result.AdminPrincipalID, result.Timezone)
	if err != nil {
		return nil, fmt.Errorf("write school onboarding audit event: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit school onboarding transaction: %w", err)
	}
	return result, nil
}


// UpdateSchoolTimezone serializes changes per school, verifies the reviewed
// previous value against the row-locked value, and writes the metadata update
// and audit event atomically. Existing calendar DATEs and UTC timestamps are
// intentionally left untouched.
type SchoolTimezoneUpdateResult struct {
	SchoolID int64 `json:"school_id"`
	PreviousTimezone *string `json:"previous_timezone"`
	Timezone string `json:"timezone"`
	Changed bool `json:"changed"`
}

var (
	ErrPlatformSchoolTimezoneUpdateDenied = errors.New("platform school timezone update is not authorized")
	ErrPlatformSchoolNotFound = errors.New("platform school not found")
	ErrPlatformSchoolTimezoneConfirmationRequired = errors.New("changing an existing school timezone requires explicit confirmation")
	ErrPlatformSchoolTimezoneStateChanged = errors.New("school timezone changed after the update was reviewed")
)

func (r *SchoolOnboardingRepository) UpdateSchoolTimezone(ctx context.Context, actorPrincipalID, schoolID int64, timezone, reason string, expectedPreviousTimezone *string, confirmed bool) (*SchoolTimezoneUpdateResult, error) {
	if r == nil || r.db == nil || actorPrincipalID <= 0 || schoolID <= 0 || timezone == "" {
		return nil, ErrPlatformSchoolTimezoneUpdateDenied
	}
	tx, err := r.db.Begin(ctx)
	if err != nil { return nil, fmt.Errorf("begin school timezone update: %w", err) }
	defer func() { _ = tx.Rollback(ctx) }()

	var authorized bool
	err = tx.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM auth_principals ap
			JOIN principal_roles pr ON pr.principal_id=ap.id AND pr.revoked_at IS NULL
			JOIN roles r ON r.id=pr.role_id
			JOIN role_permissions rp ON rp.role_id=r.id
			JOIN permissions p ON p.id=rp.permission_id
			WHERE ap.id=$1 AND ap.principal_type='platform_admin' AND ap.status='active'
			  AND r.principal_type='platform_admin' AND r.scope_type='platform'
			  AND r.role_key='platform_admin' AND r.is_system=TRUE
			  AND p.permission_key='platform.schools.update' AND p.scope_type='platform' AND p.is_active=TRUE
		)
	`, actorPrincipalID).Scan(&authorized)
	if err != nil { return nil, fmt.Errorf("authorize school timezone update: %w", err) }
	if !authorized { return nil, ErrPlatformSchoolTimezoneUpdateDenied }

	var previous *string
	err = tx.QueryRow(ctx, `SELECT timezone FROM schools WHERE id=$1 FOR UPDATE`, schoolID).Scan(&previous)
	if errors.Is(err, pgx.ErrNoRows) { return nil, ErrPlatformSchoolNotFound }
	if err != nil { return nil, fmt.Errorf("lock school timezone metadata: %w", err) }

	if !sameSchoolTimezone(previous, expectedPreviousTimezone) {
		return nil, ErrPlatformSchoolTimezoneStateChanged
	}

	result := &SchoolTimezoneUpdateResult{SchoolID:schoolID, PreviousTimezone:previous, Timezone:timezone}
	if previous != nil && *previous == timezone {
		if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit unchanged school timezone: %w", err) }
		return result, nil
	}
	if previous != nil && !confirmed { return nil, ErrPlatformSchoolTimezoneConfirmationRequired }

	if _, err := tx.Exec(ctx, `UPDATE schools SET timezone=$2 WHERE id=$1`, schoolID, timezone); err != nil {
		return nil, fmt.Errorf("update school timezone metadata: %w", err)
	}
	_, err = tx.Exec(ctx, `
		INSERT INTO audit_events(actor_principal_id, school_id, action, resource_type, resource_id, outcome, metadata)
		VALUES($1,$2::bigint,'platform.school.timezone.updated','school',$2::text,'success',
		       jsonb_build_object('previous_timezone',$3::text,'new_timezone',$4::text,'reason',$5::text))
	`, actorPrincipalID, schoolID, previous, timezone, reason)
	if err != nil { return nil, fmt.Errorf("audit school timezone update: %w", err) }
	if err := tx.Commit(ctx); err != nil { return nil, fmt.Errorf("commit school timezone update: %w", err) }
	result.Changed = true
	return result, nil
}

func sameSchoolTimezone(left, right *string) bool {
	if left == nil || right == nil { return left == nil && right == nil }
	return *left == *right
}

func mapSchoolOnboardingError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		switch pgErr.ConstraintName {
		case "schools_code_key":
			return ErrSchoolCodeTaken
		case "ux_users_username_global":
			return ErrUsernameTaken
		}
	}
	return fmt.Errorf("create school and initial administrator: %w", err)
}


// ListPlatformSchools returns school records only to an active Platform Admin
// with the explicit platform.schools.read permission.
func (r *SchoolOnboardingRepository) ListPlatformSchools(ctx context.Context, actorPrincipalID int64) ([]PlatformSchoolRecord, error) {
	if r == nil || r.db == nil || actorPrincipalID <= 0 {
		return nil, ErrPlatformSchoolListDenied
	}
	var authorized bool
	if err := r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM auth_principals ap
			JOIN principal_roles pr ON pr.principal_id = ap.id AND pr.revoked_at IS NULL
			JOIN roles role ON role.id = pr.role_id
			JOIN role_permissions rp ON rp.role_id = role.id
			JOIN permissions p ON p.id = rp.permission_id
			WHERE ap.id = $1
			  AND ap.principal_type = 'platform_admin'
			  AND ap.status = 'active'
			  AND role.scope_type = 'platform'
			  AND role.school_id IS NULL
			  AND role.principal_type = 'platform_admin'
			  AND role.role_key = 'platform_admin'
			  AND role.is_system = TRUE
			  AND p.permission_key = 'platform.schools.read'
			  AND p.scope_type = 'platform'
			  AND p.is_active = TRUE
		)
	`, actorPrincipalID).Scan(&authorized); err != nil {
		return nil, fmt.Errorf("authorize platform school listing: %w", err)
	}
	if !authorized {
		return nil, ErrPlatformSchoolListDenied
	}
	rows, err := r.db.Query(ctx, `
		SELECT id, name, code, status, created_at, timezone,
		       (timezone IS NOT NULL AND EXISTS (SELECT 1 FROM pg_timezone_names zone WHERE zone.name = schools.timezone)) AS timezone_valid_in_postgres
		FROM schools
		ORDER BY LOWER(name), id
	`)
	if err != nil {
		return nil, fmt.Errorf("list platform schools: %w", err)
	}
	defer rows.Close()
	schools := make([]PlatformSchoolRecord, 0)
	for rows.Next() {
		var school PlatformSchoolRecord
        var timezoneValidInPostgres bool
		if err := rows.Scan(&school.ID, &school.Name, &school.Code, &school.Status, &school.CreatedAt, &school.Timezone, &timezoneValidInPostgres); err != nil {
			return nil, fmt.Errorf("scan platform school: %w", err)
		}
		school.TimezoneConfigured = school.Timezone != nil && *school.Timezone != ""
        school.TimezoneValid = timezoneValidInPostgres && school.TimezoneConfigured && schooltime.ValidateIdentifier(*school.Timezone) == nil
		schools = append(schools, school)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate platform schools: %w", err)
	}
	return schools, nil
}
